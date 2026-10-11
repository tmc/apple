// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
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
//   - [VMUObjectIdentifier.FindCFTypes]
//   - [VMUObjectIdentifier.LabelForNSStringMappedSizeRemoteAddressPrintDetail]
//   - [VMUObjectIdentifier._returnFaultedClassOfType]
//   - [VMUObjectIdentifier._symbolicator]
//   - [VMUObjectIdentifier.ClassInfoForNonobjectMemoryLength]
//   - [VMUObjectIdentifier.SymbolForAddress]
//   - [VMUObjectIdentifier.LabelForCStructureWithMemoryLengthRemoteAddressClassInfo]
//   - [VMUObjectIdentifier.NoLabelForOSXPCObjectLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForProtocolLengthRemoteAddress]
//   - [VMUObjectIdentifier.OsMajorMinorVersionString]
//   - [VMUObjectIdentifier.LabelForTaggedPointer]
//   - [VMUObjectIdentifier._scanner]
//   - [VMUObjectIdentifier.LabelForNSBundleLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSXPCStringLengthRemoteAddress]
//   - [VMUObjectIdentifier.UniquifyStringLabelStringTypePrintDetail]
//   - [VMUObjectIdentifier._findObjCAndSwiftClassesFromClassRecursionDepth]
//   - [VMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPath]
//   - [VMUObjectIdentifier._isUnrealizedObjCClassRecursionDepth]
//   - [VMUObjectIdentifier.ClassInfoForObjCClassStructurePointerType]
//   - [VMUObjectIdentifier.LabelForMemoryLengthRemoteAddressClassInfo]
//   - [VMUObjectIdentifier.LabelForItemCount]
//   - [VMUObjectIdentifier.FlushRemoteMirrorMemoryCache]
//   - [VMUObjectIdentifier.LabelForClassStructureLengthRemoteAddress]
//   - [VMUObjectIdentifier.AddressOfSymbolInLibrary]
//   - [VMUObjectIdentifier.ClassInfoForCFTypeInstanceLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSNumberLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSConcreteHashTableLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForSwiftDictionaryStorageLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSURLLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSXPCActivityLengthRemoteAddress]
//   - [VMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [VMUObjectIdentifier.LabelForNSXPCInterfaceLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForSwiftContiguousArrayStorageLengthRemoteAddress]
//   - [VMUObjectIdentifier.BuildIsaToObjectLabelHandlerMap]
//   - [VMUObjectIdentifier.LabelForMemoryLength]
//   - [VMUObjectIdentifier.ClassInfoForMemoryLengthRemoteAddress]
//   - [VMUObjectIdentifier._loadSwiftAsyncTaskAndSlabRecognitionInfo]
//   - [VMUObjectIdentifier.ClassNameForTaggedPointer]
//   - [VMUObjectIdentifier.LabelForNSCFSetLengthRemoteAddress]
//   - [VMUObjectIdentifier.SymbolForRemoteAddress]
//   - [VMUObjectIdentifier.TranslateIsaPointer]
//   - [VMUObjectIdentifier.LabelForNSSetLengthRemoteAddress]
//   - [VMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex]
//   - [VMUObjectIdentifier.LabelFor_RBSAssertionDescriptorLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSDispatchQueueLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForMemoryLengthRemoteAddress]
//   - [VMUObjectIdentifier.CountFromPointerInAutoreleasePool]
//   - [VMUObjectIdentifier.LabelForNSCFDataLengthRemoteAddress]
//   - [VMUObjectIdentifier._faultClassOfType]
//   - [VMUObjectIdentifier.LabelForCFBundleLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [VMUObjectIdentifier.LabelFor__NSMallocBlock__LengthRemoteAddress]
//   - [VMUObjectIdentifier._isValidInstanceLengthExpectedLength]
//   - [VMUObjectIdentifier._populateSwiftABIVariables]
//   - [VMUObjectIdentifier.CreateAutoreleasePoolPageLayout]
//   - [VMUObjectIdentifier.FormattedDateLabel]
//   - [VMUObjectIdentifier._remoteAddressIsOKtoRead]
//   - [VMUObjectIdentifier.LabelForNSConcreteAttributedStringLengthRemoteAddress]
//   - [VMUObjectIdentifier.FindCFTypes_version2]
//   - [VMUObjectIdentifier.LabelForSwiftSetStorageLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSArrayLengthRemoteAddress]
//   - [VMUObjectIdentifier.FindObjCAndSwiftClasses]
//   - [VMUObjectIdentifier.FindFutureClasses]
//   - [VMUObjectIdentifier.LabelForNSDictionaryLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSStringLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSCFDictionaryLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForICUUnicodeStringLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSXPCConnectionLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForMallocBlock]
//   - [VMUObjectIdentifier.IsTaggedPointer]
//   - [VMUObjectIdentifier._classInfoWithPthreadType]
//   - [VMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [VMUObjectIdentifier.Destroy_libSwiftRemoteMirror]
//   - [VMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForObjectOfClassAtOffsetOfObjectWithLength]
//   - [VMUObjectIdentifier.LabelForClassDataRWLengthRemoteAddress]
//   - [VMUObjectIdentifier._generateClassInfosForObjCClassStructurePointerTypes]
//   - [VMUObjectIdentifier._classInfoForMemoryLengthAtOffsetRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSCFStringAtRemoteAddressPrintDetail]
//   - [VMUObjectIdentifier.LabelForOSDispatchMachLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSXPCObjectLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForClassDataExtRWLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelFor_NSActivityAssertionLengthRemoteAddress]
//   - [VMUObjectIdentifier.ClassInfoForMemoryLength]
//   - [VMUObjectIdentifier.FindCFTypes_version1]
//   - [VMUObjectIdentifier.LabelForNSDateLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSConcreteDataLengthRemoteAddress]
//   - [VMUObjectIdentifier.ClassInfoForObjectWithRange]
//   - [VMUObjectIdentifier.LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress]
//   - [VMUObjectIdentifier.LoadSwiftReflectionLibraries]
//   - [VMUObjectIdentifier.LabelForOSLogLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSTransactionLengthRemoteAddress]
//   - [VMUObjectIdentifier.CFTypeCount]
//   - [VMUObjectIdentifier.ClassInfoIndexForObjCClassStructurePointerType]
//   - [VMUObjectIdentifier.LabelForOSXPCConnectionLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForCoreMediaFigObjectLengthRemoteAddress]
//   - [VMUObjectIdentifier.Dealloc]
//   - [VMUObjectIdentifier.LabelForNSInlineDataLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForOSXPCDictionaryLengthRemoteAddress]
//   - [VMUObjectIdentifier.SwiftClassCount]
//   - [VMUObjectIdentifier.LabelForClassDataROLengthRemoteAddress]
//   - [VMUObjectIdentifier.LabelForNSPathStore2LengthRemoteAddress]
//   - [VMUObjectIdentifier.ObjCclassCount]
//   - [VMUObjectIdentifier._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut]
//   - [VMUObjectIdentifier._populateSwiftReflectionInfo]
//   - [VMUObjectIdentifier._findOffsetsInOSXPCConnectionLength]
//   - [VMUObjectIdentifier.LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress]
//   - [VMUObjectIdentifier.SetupIsaTranslator]
//   - [VMUObjectIdentifier.InitWithTaskSymbolicatorScanner]
//   - [VMUObjectIdentifier.InitWithTaskSymbolicator]
//   - [VMUObjectIdentifier.InitWithTask]
//   - [VMUObjectIdentifier.InitWithVMUTaskSymbolicatorScanner]
//   - [VMUObjectIdentifier.LibobjcSymbolOwner]
//   - [VMUObjectIdentifier.SwiftRuntimeInfoStableABI]
//   - [VMUObjectIdentifier.SwiftRuntimeInfoPreABI]
//   - [VMUObjectIdentifier.SwiftMirror]
//   - [VMUObjectIdentifier.HasSwiftContent]
//   - [VMUObjectIdentifier.HasSwiftReflection]
//   - [VMUObjectIdentifier.Scanner]
//   - [VMUObjectIdentifier.ObjcABI]
//   - [VMUObjectIdentifier.ModuleNameToBinaryPathDict]
//   - [VMUObjectIdentifier.FigBaseObjectFinalizeAddress]
//   - [VMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskMetadataIsa]
//   - [VMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa]
//   - [VMUObjectIdentifier.Task]
//   - [VMUObjectIdentifier.TaskIsDriverKit]
//   - [VMUObjectIdentifier.RealizedClasses]
//   - [VMUObjectIdentifier.TaggedPointerMask]
//   - [VMUObjectIdentifier.Symbolicator]
//   - [VMUObjectIdentifier.ObjectContentLevel]
//   - [VMUObjectIdentifier.SetObjectContentLevel]
//   - [VMUObjectIdentifier.ReadonlyRegionRanges]
//   - [VMUObjectIdentifier.SetReadonlyRegionRanges]
//   - [VMUObjectIdentifier.ValidVMRange]
//   - [VMUObjectIdentifier.SetValidVMRange]
//   - [VMUObjectIdentifier.AutoreleasePoolPageLayout]
//   - [VMUObjectIdentifier.VmuTask]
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
//   - [IVMUObjectIdentifier.FindCFTypes]
//   - [IVMUObjectIdentifier.LabelForNSStringMappedSizeRemoteAddressPrintDetail]
//   - [IVMUObjectIdentifier._returnFaultedClassOfType]
//   - [IVMUObjectIdentifier._symbolicator]
//   - [IVMUObjectIdentifier.ClassInfoForNonobjectMemoryLength]
//   - [IVMUObjectIdentifier.SymbolForAddress]
//   - [IVMUObjectIdentifier.LabelForCStructureWithMemoryLengthRemoteAddressClassInfo]
//   - [IVMUObjectIdentifier.NoLabelForOSXPCObjectLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForProtocolLengthRemoteAddress]
//   - [IVMUObjectIdentifier.OsMajorMinorVersionString]
//   - [IVMUObjectIdentifier.LabelForTaggedPointer]
//   - [IVMUObjectIdentifier._scanner]
//   - [IVMUObjectIdentifier.LabelForNSBundleLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSXPCStringLengthRemoteAddress]
//   - [IVMUObjectIdentifier.UniquifyStringLabelStringTypePrintDetail]
//   - [IVMUObjectIdentifier._findObjCAndSwiftClassesFromClassRecursionDepth]
//   - [IVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPath]
//   - [IVMUObjectIdentifier._isUnrealizedObjCClassRecursionDepth]
//   - [IVMUObjectIdentifier.ClassInfoForObjCClassStructurePointerType]
//   - [IVMUObjectIdentifier.LabelForMemoryLengthRemoteAddressClassInfo]
//   - [IVMUObjectIdentifier.LabelForItemCount]
//   - [IVMUObjectIdentifier.FlushRemoteMirrorMemoryCache]
//   - [IVMUObjectIdentifier.LabelForClassStructureLengthRemoteAddress]
//   - [IVMUObjectIdentifier.AddressOfSymbolInLibrary]
//   - [IVMUObjectIdentifier.ClassInfoForCFTypeInstanceLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSNumberLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSConcreteHashTableLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForSwiftDictionaryStorageLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSURLLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSXPCActivityLengthRemoteAddress]
//   - [IVMUObjectIdentifier.EnumerateAllClassInfosWithBlock]
//   - [IVMUObjectIdentifier.LabelForNSXPCInterfaceLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForSwiftContiguousArrayStorageLengthRemoteAddress]
//   - [IVMUObjectIdentifier.BuildIsaToObjectLabelHandlerMap]
//   - [IVMUObjectIdentifier.LabelForMemoryLength]
//   - [IVMUObjectIdentifier.ClassInfoForMemoryLengthRemoteAddress]
//   - [IVMUObjectIdentifier._loadSwiftAsyncTaskAndSlabRecognitionInfo]
//   - [IVMUObjectIdentifier.ClassNameForTaggedPointer]
//   - [IVMUObjectIdentifier.LabelForNSCFSetLengthRemoteAddress]
//   - [IVMUObjectIdentifier.SymbolForRemoteAddress]
//   - [IVMUObjectIdentifier.TranslateIsaPointer]
//   - [IVMUObjectIdentifier.LabelForNSSetLengthRemoteAddress]
//   - [IVMUObjectIdentifier.ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex]
//   - [IVMUObjectIdentifier.LabelFor_RBSAssertionDescriptorLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSDispatchQueueLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForMemoryLengthRemoteAddress]
//   - [IVMUObjectIdentifier.CountFromPointerInAutoreleasePool]
//   - [IVMUObjectIdentifier.LabelForNSCFDataLengthRemoteAddress]
//   - [IVMUObjectIdentifier._faultClassOfType]
//   - [IVMUObjectIdentifier.LabelForCFBundleLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForMallocBlockUsingHandlerBlock]
//   - [IVMUObjectIdentifier.LabelFor__NSMallocBlock__LengthRemoteAddress]
//   - [IVMUObjectIdentifier._isValidInstanceLengthExpectedLength]
//   - [IVMUObjectIdentifier._populateSwiftABIVariables]
//   - [IVMUObjectIdentifier.CreateAutoreleasePoolPageLayout]
//   - [IVMUObjectIdentifier.FormattedDateLabel]
//   - [IVMUObjectIdentifier._remoteAddressIsOKtoRead]
//   - [IVMUObjectIdentifier.LabelForNSConcreteAttributedStringLengthRemoteAddress]
//   - [IVMUObjectIdentifier.FindCFTypes_version2]
//   - [IVMUObjectIdentifier.LabelForSwiftSetStorageLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSArrayLengthRemoteAddress]
//   - [IVMUObjectIdentifier.FindObjCAndSwiftClasses]
//   - [IVMUObjectIdentifier.FindFutureClasses]
//   - [IVMUObjectIdentifier.LabelForNSDictionaryLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSStringLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSCFDictionaryLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForICUUnicodeStringLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSXPCConnectionLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForMallocBlock]
//   - [IVMUObjectIdentifier.IsTaggedPointer]
//   - [IVMUObjectIdentifier._classInfoWithPthreadType]
//   - [IVMUObjectIdentifier.EnumerateRealizedClassInfosWithBlock]
//   - [IVMUObjectIdentifier.Destroy_libSwiftRemoteMirror]
//   - [IVMUObjectIdentifier.LabelForSwiftStringStorageLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForObjectOfClassAtOffsetOfObjectWithLength]
//   - [IVMUObjectIdentifier.LabelForClassDataRWLengthRemoteAddress]
//   - [IVMUObjectIdentifier._generateClassInfosForObjCClassStructurePointerTypes]
//   - [IVMUObjectIdentifier._classInfoForMemoryLengthAtOffsetRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSCFStringAtRemoteAddressPrintDetail]
//   - [IVMUObjectIdentifier.LabelForOSDispatchMachLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSXPCObjectLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForClassDataExtRWLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelFor_NSActivityAssertionLengthRemoteAddress]
//   - [IVMUObjectIdentifier.ClassInfoForMemoryLength]
//   - [IVMUObjectIdentifier.FindCFTypes_version1]
//   - [IVMUObjectIdentifier.LabelForNSDateLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSConcreteDataLengthRemoteAddress]
//   - [IVMUObjectIdentifier.ClassInfoForObjectWithRange]
//   - [IVMUObjectIdentifier.LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LoadSwiftReflectionLibraries]
//   - [IVMUObjectIdentifier.LabelForOSLogLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSTransactionLengthRemoteAddress]
//   - [IVMUObjectIdentifier.CFTypeCount]
//   - [IVMUObjectIdentifier.ClassInfoIndexForObjCClassStructurePointerType]
//   - [IVMUObjectIdentifier.LabelForOSXPCConnectionLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForCoreMediaFigObjectLengthRemoteAddress]
//   - [IVMUObjectIdentifier.Dealloc]
//   - [IVMUObjectIdentifier.LabelForNSInlineDataLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForOSXPCDictionaryLengthRemoteAddress]
//   - [IVMUObjectIdentifier.SwiftClassCount]
//   - [IVMUObjectIdentifier.LabelForClassDataROLengthRemoteAddress]
//   - [IVMUObjectIdentifier.LabelForNSPathStore2LengthRemoteAddress]
//   - [IVMUObjectIdentifier.ObjCclassCount]
//   - [IVMUObjectIdentifier._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut]
//   - [IVMUObjectIdentifier._populateSwiftReflectionInfo]
//   - [IVMUObjectIdentifier._findOffsetsInOSXPCConnectionLength]
//   - [IVMUObjectIdentifier.LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress]
//   - [IVMUObjectIdentifier.SetupIsaTranslator]
//   - [IVMUObjectIdentifier.InitWithTaskSymbolicatorScanner]
//   - [IVMUObjectIdentifier.InitWithTaskSymbolicator]
//   - [IVMUObjectIdentifier.InitWithTask]
//   - [IVMUObjectIdentifier.InitWithVMUTaskSymbolicatorScanner]
//   - [IVMUObjectIdentifier.LibobjcSymbolOwner]
//   - [IVMUObjectIdentifier.SwiftRuntimeInfoStableABI]
//   - [IVMUObjectIdentifier.SwiftRuntimeInfoPreABI]
//   - [IVMUObjectIdentifier.SwiftMirror]
//   - [IVMUObjectIdentifier.HasSwiftContent]
//   - [IVMUObjectIdentifier.HasSwiftReflection]
//   - [IVMUObjectIdentifier.Scanner]
//   - [IVMUObjectIdentifier.ObjcABI]
//   - [IVMUObjectIdentifier.ModuleNameToBinaryPathDict]
//   - [IVMUObjectIdentifier.FigBaseObjectFinalizeAddress]
//   - [IVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskMetadataIsa]
//   - [IVMUObjectIdentifier.SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa]
//   - [IVMUObjectIdentifier.Task]
//   - [IVMUObjectIdentifier.TaskIsDriverKit]
//   - [IVMUObjectIdentifier.RealizedClasses]
//   - [IVMUObjectIdentifier.TaggedPointerMask]
//   - [IVMUObjectIdentifier.Symbolicator]
//   - [IVMUObjectIdentifier.ObjectContentLevel]
//   - [IVMUObjectIdentifier.SetObjectContentLevel]
//   - [IVMUObjectIdentifier.ReadonlyRegionRanges]
//   - [IVMUObjectIdentifier.SetReadonlyRegionRanges]
//   - [IVMUObjectIdentifier.ValidVMRange]
//   - [IVMUObjectIdentifier.SetValidVMRange]
//   - [IVMUObjectIdentifier.AutoreleasePoolPageLayout]
//   - [IVMUObjectIdentifier.VmuTask]
type IVMUObjectIdentifier interface {
	objectivec.IObject

	// Topic: Methods

	FindCFTypes()
	LabelForNSStringMappedSizeRemoteAddressPrintDetail(nsstring unsafe.Pointer, size uint64, address uint64, detail bool) objectivec.IObject
	_returnFaultedClassOfType(_class uint64, type_ uint32) objectivec.IObject
	_symbolicator() unsafe.Pointer
	ClassInfoForNonobjectMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject
	SymbolForAddress(address uint64) unsafe.Pointer
	LabelForCStructureWithMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject
	NoLabelForOSXPCObjectLengthRemoteAddress(osxpcobject unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForProtocolLengthRemoteAddress(protocol_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	OsMajorMinorVersionString() objectivec.IObject
	LabelForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject
	_scanner() objectivec.IObject
	LabelForNSBundleLengthRemoteAddress(nsbundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCStringLengthRemoteAddress(osxpcstring unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	UniquifyStringLabelStringTypePrintDetail(label objectivec.IObject, type_ int, detail bool) objectivec.IObject
	_findObjCAndSwiftClassesFromClassRecursionDepth(_class uint64, depth uint32)
	ClassInfoWithNonobjectTypeBinaryPath(type_ objectivec.IObject, path objectivec.IObject) objectivec.IObject
	_isUnrealizedObjCClassRecursionDepth(cclass uint64, depth uint32) bool
	ClassInfoForObjCClassStructurePointerType(type_ uint32) objectivec.IObject
	LabelForMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject
	LabelForItemCount(count int64) objectivec.IObject
	FlushRemoteMirrorMemoryCache()
	LabelForClassStructureLengthRemoteAddress(structure unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	AddressOfSymbolInLibrary(symbol string, library string) uint64
	ClassInfoForCFTypeInstanceLengthRemoteAddress(instance unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSNumberLengthRemoteAddress(nsnumber unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSConcreteHashTableLengthRemoteAddress(table unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForSwiftDictionaryStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSURLLengthRemoteAddress(nsurl unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCActivityLengthRemoteAddress(osxpcactivity unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	EnumerateAllClassInfosWithBlock(block unsafe.Pointer)
	LabelForNSXPCInterfaceLengthRemoteAddress(nsxpcinterface unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForSwiftContiguousArrayStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	BuildIsaToObjectLabelHandlerMap()
	LabelForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject
	ClassInfoForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	_loadSwiftAsyncTaskAndSlabRecognitionInfo()
	ClassNameForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject
	LabelForNSCFSetLengthRemoteAddress(nscfset unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	SymbolForRemoteAddress(address uint64) objectivec.IObject
	TranslateIsaPointer(pointer uint64) uint64
	LabelForNSSetLengthRemoteAddress(nsset unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex(type_ objectivec.IObject, path objectivec.IObject, index *uint32) objectivec.IObject
	LabelFor_RBSAssertionDescriptorLengthRemoteAddress(descriptor unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSDispatchQueueLengthRemoteAddress(queue unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	CountFromPointerInAutoreleasePool(pool unsafe.Pointer) uint64
	LabelForNSCFDataLengthRemoteAddress(nscfdata unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	_faultClassOfType(_class uint64, type_ uint32)
	LabelForCFBundleLengthRemoteAddress(cfbundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForMallocBlockUsingHandlerBlock(block unsafe.Pointer, block2 unsafe.Pointer) objectivec.IObject
	LabelFor__NSMallocBlock__LengthRemoteAddress(block__ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	_isValidInstanceLengthExpectedLength(length uint64, length2 uint64) bool
	_populateSwiftABIVariables()
	CreateAutoreleasePoolPageLayout() unsafe.Pointer
	FormattedDateLabel(label objectivec.IObject) objectivec.IObject
	_remoteAddressIsOKtoRead(read uint64) bool
	LabelForNSConcreteAttributedStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	FindCFTypes_version2()
	LabelForSwiftSetStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSArrayLengthRemoteAddress(nsarray unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	FindObjCAndSwiftClasses()
	FindFutureClasses()
	LabelForNSDictionaryLengthRemoteAddress(nsdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSStringLengthRemoteAddress(nsstring unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSCFDictionaryLengthRemoteAddress(nscfdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForICUUnicodeStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSXPCConnectionLengthRemoteAddress(nsxpcconnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForMallocBlock(block unsafe.Pointer) objectivec.IObject
	IsTaggedPointer(pointer unsafe.Pointer) bool
	_classInfoWithPthreadType(type_ objectivec.IObject) objectivec.IObject
	EnumerateRealizedClassInfosWithBlock(block unsafe.Pointer)
	Destroy_libSwiftRemoteMirror()
	LabelForSwiftStringStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForObjectOfClassAtOffsetOfObjectWithLength(_class objectivec.IObject, offset uint32, object unsafe.Pointer, length uint64) objectivec.IObject
	LabelForClassDataRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	_generateClassInfosForObjCClassStructurePointerTypes()
	_classInfoForMemoryLengthAtOffsetRemoteAddress(memory unsafe.Pointer, length uint64, offset uint64, address uint64) objectivec.IObject
	LabelForNSCFStringAtRemoteAddressPrintDetail(address uint64, detail bool) objectivec.IObject
	LabelForOSDispatchMachLengthRemoteAddress(mach unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCObjectLengthRemoteAddress(osxpcobject unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForClassDataExtRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelFor_NSActivityAssertionLengthRemoteAddress(assertion unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	ClassInfoForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject
	FindCFTypes_version1()
	LabelForNSDateLengthRemoteAddress(nsdate unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSConcreteDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	ClassInfoForObjectWithRange(range_ unsafe.Pointer) objectivec.IObject
	LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress(container unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LoadSwiftReflectionLibraries()
	LabelForOSLogLengthRemoteAddress(oslog unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSTransactionLengthRemoteAddress(ostransaction unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	CFTypeCount() uint64
	ClassInfoIndexForObjCClassStructurePointerType(type_ uint32) uint32
	LabelForOSXPCConnectionLengthRemoteAddress(osxpcconnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForCoreMediaFigObjectLengthRemoteAddress(object unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	Dealloc()
	LabelForNSInlineDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForOSXPCDictionaryLengthRemoteAddress(osxpcdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	SwiftClassCount() uint64
	LabelForClassDataROLengthRemoteAddress(ro unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	LabelForNSPathStore2LengthRemoteAddress(store2 unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	ObjCclassCount() uint64
	_isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vtable uint64, address uint64, symbol unsafe.Pointer, out *int8) bool
	_populateSwiftReflectionInfo(info unsafe.Pointer) int
	_findOffsetsInOSXPCConnectionLength(osxpcconnection unsafe.Pointer, length uint64)
	LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress(node unsafe.Pointer, length uint64, address uint64) objectivec.IObject
	SetupIsaTranslator()
	InitWithTaskSymbolicatorScanner(task uint32, symbolicator unsafe.Pointer, scanner objectivec.IObject) VMUObjectIdentifier
	InitWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) VMUObjectIdentifier
	InitWithTask(task uint32) VMUObjectIdentifier
	InitWithVMUTaskSymbolicatorScanner(vmutask objectivec.IObject, symbolicator unsafe.Pointer, scanner objectivec.IObject) VMUObjectIdentifier
	LibobjcSymbolOwner() unsafe.Pointer
	SwiftRuntimeInfoStableABI() IVMUSwiftRuntimeInfo
	SwiftRuntimeInfoPreABI() IVMUSwiftRuntimeInfo
	SwiftMirror() unsafe.Pointer
	HasSwiftContent() bool
	HasSwiftReflection() bool
	Scanner() IVMUTaskMemoryScanner
	ObjcABI() uint32
	ModuleNameToBinaryPathDict() foundation.INSDictionary
	FigBaseObjectFinalizeAddress() uint64
	SwiftConcurrencyDebugAsyncTaskMetadataIsa() uint64
	SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa() uint64
	Task() uint32
	TaskIsDriverKit() bool
	RealizedClasses() IVMUClassInfoMap
	TaggedPointerMask() uint64
	Symbolicator() unsafe.Pointer
	ObjectContentLevel() uint32
	SetObjectContentLevel(value uint32)
	ReadonlyRegionRanges() IVMURangeArray
	SetReadonlyRegionRanges(value IVMURangeArray)
	ValidVMRange() unsafe.Pointer
	SetValidVMRange(value unsafe.Pointer)
	AutoreleasePoolPageLayout() unsafe.Pointer
	VmuTask() IVMUTask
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return VMUObjectIdentifierFromID(rv)
}

func NewVMUObjectIdentifierWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) VMUObjectIdentifier {
	instance := getVMUObjectIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return VMUObjectIdentifierFromID(rv)
}

func NewVMUObjectIdentifierWithTaskSymbolicatorScanner(task uint32, symbolicator unsafe.Pointer, scanner objectivec.IObject) VMUObjectIdentifier {
	instance := getVMUObjectIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:symbolicator:scanner:"), task, symbolicator, scanner)
	return VMUObjectIdentifierFromID(rv)
}

func NewVMUObjectIdentifierWithVMUTaskSymbolicatorScanner(vmutask objectivec.IObject, symbolicator unsafe.Pointer, scanner objectivec.IObject) VMUObjectIdentifier {
	instance := getVMUObjectIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMUTask:symbolicator:scanner:"), vmutask, symbolicator, scanner)
	return VMUObjectIdentifierFromID(rv)
}

func (v VMUObjectIdentifier) FindCFTypes() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("findCFTypes"))
}
func (v VMUObjectIdentifier) LabelForNSStringMappedSizeRemoteAddressPrintDetail(nsstring unsafe.Pointer, size uint64, address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSString:mappedSize:remoteAddress:printDetail:"), nsstring, size, address, detail)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) _returnFaultedClassOfType(_class uint64, type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_returnFaultedClass:ofType:"), _class, type_)
	return objectivec.Object{ID: rv}
}

// ReturnFaultedClassOfType is an exported wrapper for the private method _returnFaultedClassOfType.
func (v VMUObjectIdentifier) ReturnFaultedClassOfType(_class uint64, type_ uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_returnFaultedClass:ofType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_returnFaultedClass:ofType:"}
		return nil, err
	}
	return v._returnFaultedClassOfType(_class, type_), nil
}

// CanReturnFaultedClassOfType reports whether the receiver responds to the private selector _returnFaultedClass:ofType:.
func (v VMUObjectIdentifier) CanReturnFaultedClassOfType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_returnFaultedClass:ofType:"))
}
func (v VMUObjectIdentifier) _symbolicator() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("_symbolicator"))
	return rv
}
func (v VMUObjectIdentifier) ClassInfoForNonobjectMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForNonobjectMemory:length:"), memory, length)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) SymbolForAddress(address uint64) unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("symbolForAddress:"), address)
	return rv
}
func (v VMUObjectIdentifier) LabelForCStructureWithMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForCStructureWithMemory:length:remoteAddress:classInfo:"), memory, length, address, info)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) NoLabelForOSXPCObjectLengthRemoteAddress(osxpcobject unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("noLabelForOSXPCObject:length:remoteAddress:"), osxpcobject, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForProtocolLengthRemoteAddress(protocol_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForProtocol:length:remoteAddress:"), protocol_, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) OsMajorMinorVersionString() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("osMajorMinorVersionString"))
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForTaggedPointer:"), pointer)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) _scanner() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_scanner"))
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSBundleLengthRemoteAddress(nsbundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSBundle:length:remoteAddress:"), nsbundle, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSXPCStringLengthRemoteAddress(osxpcstring unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCString:length:remoteAddress:"), osxpcstring, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) UniquifyStringLabelStringTypePrintDetail(label objectivec.IObject, type_ int, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("uniquifyStringLabel:stringType:printDetail:"), label, type_, detail)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) _findObjCAndSwiftClassesFromClassRecursionDepth(_class uint64, depth uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:"), _class, depth)
}

// FindObjCAndSwiftClassesFromClassRecursionDepth is an exported wrapper for the private method _findObjCAndSwiftClassesFromClassRecursionDepth.
func (v VMUObjectIdentifier) FindObjCAndSwiftClassesFromClassRecursionDepth(_class uint64, depth uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findObjCAndSwiftClassesFromClass:recursionDepth:"}
		return err
	}
	v._findObjCAndSwiftClassesFromClassRecursionDepth(_class, depth)
	return nil
}

// CanFindObjCAndSwiftClassesFromClassRecursionDepth reports whether the receiver responds to the private selector _findObjCAndSwiftClassesFromClass:recursionDepth:.
func (v VMUObjectIdentifier) CanFindObjCAndSwiftClassesFromClassRecursionDepth() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_findObjCAndSwiftClassesFromClass:recursionDepth:"))
}
func (v VMUObjectIdentifier) ClassInfoWithNonobjectTypeBinaryPath(type_ objectivec.IObject, path objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoWithNonobjectType:binaryPath:"), type_, path)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) _isUnrealizedObjCClassRecursionDepth(cclass uint64, depth uint32) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:"), cclass, depth)
	return rv
}

// IsUnrealizedObjCClassRecursionDepth is an exported wrapper for the private method _isUnrealizedObjCClassRecursionDepth.
func (v VMUObjectIdentifier) IsUnrealizedObjCClassRecursionDepth(cclass uint64, depth uint32) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isUnrealizedObjCClass:recursionDepth:"}
		return false, err
	}
	return v._isUnrealizedObjCClassRecursionDepth(cclass, depth), nil
}

// CanIsUnrealizedObjCClassRecursionDepth reports whether the receiver responds to the private selector _isUnrealizedObjCClass:recursionDepth:.
func (v VMUObjectIdentifier) CanIsUnrealizedObjCClassRecursionDepth() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isUnrealizedObjCClass:recursionDepth:"))
}
func (v VMUObjectIdentifier) ClassInfoForObjCClassStructurePointerType(type_ uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForObjCClassStructurePointerType:"), type_)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForMemoryLengthRemoteAddressClassInfo(memory unsafe.Pointer, length uint64, address uint64, info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForMemory:length:remoteAddress:classInfo:"), memory, length, address, info)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForItemCount(count int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForItemCount:"), count)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) FlushRemoteMirrorMemoryCache() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("flushRemoteMirrorMemoryCache"))
}
func (v VMUObjectIdentifier) LabelForClassStructureLengthRemoteAddress(structure unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForClassStructure:length:remoteAddress:"), structure, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) AddressOfSymbolInLibrary(symbol string, library string) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("addressOfSymbol:inLibrary:"), unsafe.Pointer(unsafe.StringData(symbol+"\x00")), unsafe.Pointer(unsafe.StringData(library+"\x00")))
	return rv
}
func (v VMUObjectIdentifier) ClassInfoForCFTypeInstanceLengthRemoteAddress(instance unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForCFTypeInstance:length:remoteAddress:"), instance, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSNumberLengthRemoteAddress(nsnumber unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSNumber:length:remoteAddress:"), nsnumber, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSConcreteHashTableLengthRemoteAddress(table unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSConcreteHashTable:length:remoteAddress:"), table, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForSwiftDictionaryStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForSwiftDictionaryStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSURLLengthRemoteAddress(nsurl unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSURL:length:remoteAddress:"), nsurl, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSXPCActivityLengthRemoteAddress(osxpcactivity unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCActivity:length:remoteAddress:"), osxpcactivity, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) EnumerateAllClassInfosWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateAllClassInfosWithBlock:"), block)
}
func (v VMUObjectIdentifier) LabelForNSXPCInterfaceLengthRemoteAddress(nsxpcinterface unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSXPCInterface:length:remoteAddress:"), nsxpcinterface, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForSwiftContiguousArrayStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForSwiftContiguousArrayStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) BuildIsaToObjectLabelHandlerMap() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("buildIsaToObjectLabelHandlerMap"))
}
func (v VMUObjectIdentifier) LabelForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForMemory:length:"), memory, length)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassInfoForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForMemory:length:remoteAddress:"), memory, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) _loadSwiftAsyncTaskAndSlabRecognitionInfo() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_loadSwiftAsyncTaskAndSlabRecognitionInfo"))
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
func (v VMUObjectIdentifier) ClassNameForTaggedPointer(pointer unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classNameForTaggedPointer:"), pointer)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSCFSetLengthRemoteAddress(nscfset unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSCFSet:length:remoteAddress:"), nscfset, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) SymbolForRemoteAddress(address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("symbolForRemoteAddress:"), address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) TranslateIsaPointer(pointer uint64) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("translateIsaPointer:"), pointer)
	return rv
}
func (v VMUObjectIdentifier) LabelForNSSetLengthRemoteAddress(nsset unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSSet:length:remoteAddress:"), nsset, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassInfoWithNonobjectTypeBinaryPathReturnedClassInfoIndex(type_ objectivec.IObject, path objectivec.IObject, index *uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoWithNonobjectType:binaryPath:returnedClassInfoIndex:"), type_, path, unsafe.Pointer(index))
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelFor_RBSAssertionDescriptorLengthRemoteAddress(descriptor unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelFor_RBSAssertionDescriptor:length:remoteAddress:"), descriptor, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSDispatchQueueLengthRemoteAddress(queue unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSDispatchQueue:length:remoteAddress:"), queue, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForMemoryLengthRemoteAddress(memory unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForMemory:length:remoteAddress:"), memory, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) CountFromPointerInAutoreleasePool(pool unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("countFromPointerInAutoreleasePool:"), pool)
	return rv
}
func (v VMUObjectIdentifier) LabelForNSCFDataLengthRemoteAddress(nscfdata unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSCFData:length:remoteAddress:"), nscfdata, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) _faultClassOfType(_class uint64, type_ uint32) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_faultClass:ofType:"), _class, type_)
}

// FaultClassOfType is an exported wrapper for the private method _faultClassOfType.
func (v VMUObjectIdentifier) FaultClassOfType(_class uint64, type_ uint32) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_faultClass:ofType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_faultClass:ofType:"}
		return err
	}
	v._faultClassOfType(_class, type_)
	return nil
}

// CanFaultClassOfType reports whether the receiver responds to the private selector _faultClass:ofType:.
func (v VMUObjectIdentifier) CanFaultClassOfType() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_faultClass:ofType:"))
}
func (v VMUObjectIdentifier) LabelForCFBundleLengthRemoteAddress(cfbundle unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForCFBundle:length:remoteAddress:"), cfbundle, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForMallocBlockUsingHandlerBlock(block unsafe.Pointer, block2 unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForMallocBlock:usingHandlerBlock:"), block, block2)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelFor__NSMallocBlock__LengthRemoteAddress(block__ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelFor__NSMallocBlock__:length:remoteAddress:"), block__, length, address)
	return objectivec.Object{ID: rv}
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
func (v VMUObjectIdentifier) _populateSwiftABIVariables() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_populateSwiftABIVariables"))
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
func (v VMUObjectIdentifier) CreateAutoreleasePoolPageLayout() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("createAutoreleasePoolPageLayout"))
	return rv
}
func (v VMUObjectIdentifier) FormattedDateLabel(label objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("formattedDateLabel:"), label)
	return objectivec.Object{ID: rv}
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
func (v VMUObjectIdentifier) LabelForNSConcreteAttributedStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSConcreteAttributedString:length:remoteAddress:"), string_, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) FindCFTypes_version2() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("findCFTypes_version2"))
}
func (v VMUObjectIdentifier) LabelForSwiftSetStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForSwiftSetStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSArrayLengthRemoteAddress(nsarray unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSArray:length:remoteAddress:"), nsarray, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) FindObjCAndSwiftClasses() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("findObjCAndSwiftClasses"))
}
func (v VMUObjectIdentifier) FindFutureClasses() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("findFutureClasses"))
}
func (v VMUObjectIdentifier) LabelForNSDictionaryLengthRemoteAddress(nsdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSDictionary:length:remoteAddress:"), nsdictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSStringLengthRemoteAddress(nsstring unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSString:length:remoteAddress:"), nsstring, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSCFDictionaryLengthRemoteAddress(nscfdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSCFDictionary:length:remoteAddress:"), nscfdictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForICUUnicodeStringLengthRemoteAddress(string_ unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForICUUnicodeString:length:remoteAddress:"), string_, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSXPCConnectionLengthRemoteAddress(nsxpcconnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSXPCConnection:length:remoteAddress:"), nsxpcconnection, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForMallocBlock(block unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForMallocBlock:"), block)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) IsTaggedPointer(pointer unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isTaggedPointer:"), pointer)
	return rv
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
func (v VMUObjectIdentifier) EnumerateRealizedClassInfosWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("enumerateRealizedClassInfosWithBlock:"), block)
}
func (v VMUObjectIdentifier) Destroy_libSwiftRemoteMirror() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("destroy_libSwiftRemoteMirror"))
}
func (v VMUObjectIdentifier) LabelForSwiftStringStorageLengthRemoteAddress(storage unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForSwiftStringStorage:length:remoteAddress:"), storage, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForObjectOfClassAtOffsetOfObjectWithLength(_class objectivec.IObject, offset uint32, object unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForObjectOfClass:atOffset:ofObject:withLength:"), _class, offset, object, length)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForClassDataRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForClassDataRW:length:remoteAddress:"), rw, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) _generateClassInfosForObjCClassStructurePointerTypes() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_generateClassInfosForObjCClassStructurePointerTypes"))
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
func (v VMUObjectIdentifier) LabelForNSCFStringAtRemoteAddressPrintDetail(address uint64, detail bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSCFStringAtRemoteAddress:printDetail:"), address, detail)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSDispatchMachLengthRemoteAddress(mach unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSDispatchMach:length:remoteAddress:"), mach, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSXPCObjectLengthRemoteAddress(osxpcobject unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCObject:length:remoteAddress:"), osxpcobject, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForClassDataExtRWLengthRemoteAddress(rw unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForClassDataExtRW:length:remoteAddress:"), rw, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelFor_NSActivityAssertionLengthRemoteAddress(assertion unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelFor_NSActivityAssertion:length:remoteAddress:"), assertion, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassInfoForMemoryLength(memory unsafe.Pointer, length uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForMemory:length:"), memory, length)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) FindCFTypes_version1() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("findCFTypes_version1"))
}
func (v VMUObjectIdentifier) LabelForNSDateLengthRemoteAddress(nsdate unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSDate:length:remoteAddress:"), nsdate, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSConcreteDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSConcreteData:length:remoteAddress:"), data, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ClassInfoForObjectWithRange(range_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForObjectWithRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSTaggedPointerStringCStringContainerLengthRemoteAddress(container unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSTaggedPointerStringCStringContainer:length:remoteAddress:"), container, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LoadSwiftReflectionLibraries() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("loadSwiftReflectionLibraries"))
}
func (v VMUObjectIdentifier) LabelForOSLogLengthRemoteAddress(oslog unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSLog:length:remoteAddress:"), oslog, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSTransactionLengthRemoteAddress(ostransaction unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSTransaction:length:remoteAddress:"), ostransaction, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) CFTypeCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("CFTypeCount"))
	return rv
}
func (v VMUObjectIdentifier) ClassInfoIndexForObjCClassStructurePointerType(type_ uint32) uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("classInfoIndexForObjCClassStructurePointerType:"), type_)
	return rv
}
func (v VMUObjectIdentifier) LabelForOSXPCConnectionLengthRemoteAddress(osxpcconnection unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCConnection:length:remoteAddress:"), osxpcconnection, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForCoreMediaFigObjectLengthRemoteAddress(object unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForCoreMediaFigObject:length:remoteAddress:"), object, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) Dealloc() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("dealloc"))
}
func (v VMUObjectIdentifier) LabelForNSInlineDataLengthRemoteAddress(data unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSInlineData:length:remoteAddress:"), data, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForOSXPCDictionaryLengthRemoteAddress(osxpcdictionary unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCDictionary:length:remoteAddress:"), osxpcdictionary, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) SwiftClassCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("SwiftClassCount"))
	return rv
}
func (v VMUObjectIdentifier) LabelForClassDataROLengthRemoteAddress(ro unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForClassDataRO:length:remoteAddress:"), ro, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) LabelForNSPathStore2LengthRemoteAddress(store2 unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForNSPathStore2:length:remoteAddress:"), store2, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) ObjCclassCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("ObjCclassCount"))
	return rv
}
func (v VMUObjectIdentifier) _isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vtable uint64, address uint64, symbol unsafe.Pointer, out *int8) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"), vtable, address, symbol, out)
	return rv
}

// IsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut is an exported wrapper for the private method _isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut.
func (v VMUObjectIdentifier) IsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vtable uint64, address uint64, symbol unsafe.Pointer, out *int8) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"}
		return false, err
	}
	return v._isaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut(vtable, address, symbol, out), nil
}

// CanIsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut reports whether the receiver responds to the private selector _isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:.
func (v VMUObjectIdentifier) CanIsaPointerRefersToVTableRemoteAddressSymbolSymbolNameOut() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isaPointerRefersToVTable:remoteAddress:symbol:symbolNameOut:"))
}
func (v VMUObjectIdentifier) _populateSwiftReflectionInfo(info unsafe.Pointer) int {
	rv := objc.SendIfResponds[int](v.ID, objc.Sel("_populateSwiftReflectionInfo:"), info)
	return rv
}

// PopulateSwiftReflectionInfo is an exported wrapper for the private method _populateSwiftReflectionInfo.
func (v VMUObjectIdentifier) PopulateSwiftReflectionInfo(info unsafe.Pointer) (int, error) {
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
func (v VMUObjectIdentifier) _findOffsetsInOSXPCConnectionLength(osxpcconnection unsafe.Pointer, length uint64) {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:"), osxpcconnection, length)
}

// FindOffsetsInOSXPCConnectionLength is an exported wrapper for the private method _findOffsetsInOSXPCConnectionLength.
func (v VMUObjectIdentifier) FindOffsetsInOSXPCConnectionLength(osxpcconnection unsafe.Pointer, length uint64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_findOffsetsInOSXPCConnection:length:"}
		return err
	}
	v._findOffsetsInOSXPCConnectionLength(osxpcconnection, length)
	return nil
}

// CanFindOffsetsInOSXPCConnectionLength reports whether the receiver responds to the private selector _findOffsetsInOSXPCConnection:length:.
func (v VMUObjectIdentifier) CanFindOffsetsInOSXPCConnectionLength() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_findOffsetsInOSXPCConnection:length:"))
}
func (v VMUObjectIdentifier) LabelForOSXPCDictionaryStorageNodeLengthRemoteAddress(node unsafe.Pointer, length uint64, address uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("labelForOSXPCDictionaryStorageNode:length:remoteAddress:"), node, length, address)
	return objectivec.Object{ID: rv}
}
func (v VMUObjectIdentifier) SetupIsaTranslator() {
	objc.SendIfResponds[objc.ID](v.ID, objc.Sel("setupIsaTranslator"))
}
func (v VMUObjectIdentifier) InitWithTaskSymbolicatorScanner(task uint32, symbolicator unsafe.Pointer, scanner objectivec.IObject) VMUObjectIdentifier {
	rv := objc.SendIfResponds[VMUObjectIdentifier](v.ID, objc.Sel("initWithTask:symbolicator:scanner:"), task, symbolicator, scanner)
	return rv
}
func (v VMUObjectIdentifier) InitWithTaskSymbolicator(task uint32, symbolicator unsafe.Pointer) VMUObjectIdentifier {
	rv := objc.SendIfResponds[VMUObjectIdentifier](v.ID, objc.Sel("initWithTask:symbolicator:"), task, symbolicator)
	return rv
}
func (v VMUObjectIdentifier) InitWithTask(task uint32) VMUObjectIdentifier {
	rv := objc.SendIfResponds[VMUObjectIdentifier](v.ID, objc.Sel("initWithTask:"), task)
	return rv
}
func (v VMUObjectIdentifier) InitWithVMUTaskSymbolicatorScanner(vmutask objectivec.IObject, symbolicator unsafe.Pointer, scanner objectivec.IObject) VMUObjectIdentifier {
	rv := objc.SendIfResponds[VMUObjectIdentifier](v.ID, objc.Sel("initWithVMUTask:symbolicator:scanner:"), vmutask, symbolicator, scanner)
	return rv
}

func (v VMUObjectIdentifier) LibobjcSymbolOwner() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("libobjcSymbolOwner"))
	return rv
}
func (v VMUObjectIdentifier) SwiftRuntimeInfoStableABI() IVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("swiftRuntimeInfoStableABI"))
	return VMUSwiftRuntimeInfoFromID(objc.ID(rv))
}
func (v VMUObjectIdentifier) SwiftRuntimeInfoPreABI() IVMUSwiftRuntimeInfo {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("swiftRuntimeInfoPreABI"))
	return VMUSwiftRuntimeInfoFromID(objc.ID(rv))
}
func (v VMUObjectIdentifier) SwiftMirror() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("swiftMirror"))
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
func (v VMUObjectIdentifier) Scanner() IVMUTaskMemoryScanner {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("scanner"))
	return VMUTaskMemoryScannerFromID(objc.ID(rv))
}
func (v VMUObjectIdentifier) ObjcABI() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("objcABI"))
	return rv
}
func (v VMUObjectIdentifier) ModuleNameToBinaryPathDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("moduleNameToBinaryPathDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (v VMUObjectIdentifier) FigBaseObjectFinalizeAddress() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("figBaseObjectFinalizeAddress"))
	return rv
}
func (v VMUObjectIdentifier) SwiftConcurrencyDebugAsyncTaskMetadataIsa() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("swiftConcurrencyDebugAsyncTaskMetadataIsa"))
	return rv
}
func (v VMUObjectIdentifier) SwiftConcurrencyDebugAsyncTaskSlabMetadataIsa() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("swiftConcurrencyDebugAsyncTaskSlabMetadataIsa"))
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
func (v VMUObjectIdentifier) RealizedClasses() IVMUClassInfoMap {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("realizedClasses"))
	return VMUClassInfoMapFromID(objc.ID(rv))
}
func (v VMUObjectIdentifier) TaggedPointerMask() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("taggedPointerMask"))
	return rv
}
func (v VMUObjectIdentifier) Symbolicator() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("symbolicator"))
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
func (v VMUObjectIdentifier) ValidVMRange() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("validVMRange"))
	return rv
}
func (v VMUObjectIdentifier) SetValidVMRange(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setValidVMRange:"), value)
}
func (v VMUObjectIdentifier) AutoreleasePoolPageLayout() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("autoreleasePoolPageLayout"))
	return rv
}
func (v VMUObjectIdentifier) VmuTask() IVMUTask {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("vmuTask"))
	return VMUTaskFromID(objc.ID(rv))
}
