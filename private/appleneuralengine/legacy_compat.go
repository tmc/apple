//go:build darwin

package appleneuralengine

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// Legacy macOS 26.x / v0.7.2 compatibility shims.
//
// These symbols and selectors existed in AppleNeuralEngine on macOS 26.x (and
// were exported in v0.7.2) but were renamed or removed in macOS 27.2.1.
// Keeping them in a hand-maintained compatibility file preserves v0.7.2 source
// compatibility while keeping generated *.gen.go files strictly conformant to
// macOS 27.2.1:
//   - C functions resolve lazily via BindFunc and return an explicit
//     "unavailable on this system" error on macOS 27.2.1 before dispatch.
//   - ObjC methods check objc.RespondsToSelector before dispatching and return
//     zero values without crashing when the selector is absent.

// Location is preserved for v0.7.2 API compatibility.
type Location struct {
	Field1 LocationAttr
}

var (
	legacyCSymOnce sync.Once

	legacyANEValidateMILNetworkOnHost    func(uint64, corefoundation.CFDictionaryRef) corefoundation.CFDictionaryRef
	legacyANEValidateMILNetworkOnHostErr error

	legacyANEValidateMLIRNetworkOnHost    func(uint64, corefoundation.CFDictionaryRef) corefoundation.CFDictionaryRef
	legacyANEValidateMLIRNetworkOnHostErr error

	legacyANEValidateNetworkCreateGenerateFailedGlobalIdentifier    func(objectivec.Object) corefoundation.CFDictionaryRef
	legacyANEValidateNetworkCreateGenerateFailedGlobalIdentifierErr error
)

func initLegacyCSymbols() {
	legacyCSymOnce.Do(func() {
		legacyANEValidateMILNetworkOnHostErr = BindFunc(&legacyANEValidateMILNetworkOnHost, "ANEValidateMILNetworkOnHost")
		legacyANEValidateMLIRNetworkOnHostErr = BindFunc(&legacyANEValidateMLIRNetworkOnHost, "ANEValidateMLIRNetworkOnHost")
		legacyANEValidateNetworkCreateGenerateFailedGlobalIdentifierErr = BindFunc(&legacyANEValidateNetworkCreateGenerateFailedGlobalIdentifier, "ANEValidateNetworkCreateGenerateFailedGlobalIdentifier")
	})
}

// ANEValidateMILNetworkOnHost invokes the macOS 26.x C symbol when present,
// or returns an explicit unavailability error on macOS 27.2.1+ (where it was
// renamed to [ANECreateValidationResultForMILNetworkOnHost]).
func ANEValidateMILNetworkOnHost(arg0 uint64, arg1 corefoundation.CFDictionaryRef) (corefoundation.CFDictionaryRef, error) {
	initLegacyCSymbols()
	if legacyANEValidateMILNetworkOnHost == nil {
		return 0, legacyANEValidateMILNetworkOnHostErr
	}
	return legacyANEValidateMILNetworkOnHost(arg0, arg1), nil
}

// ANEValidateMLIRNetworkOnHost invokes the macOS 26.x C symbol when present,
// or returns an explicit unavailability error on macOS 27.2.1+ (where it was
// renamed to [ANECreateValidationResultForMLIRNetworkOnHost]).
func ANEValidateMLIRNetworkOnHost(arg0 uint64, arg1 corefoundation.CFDictionaryRef) (corefoundation.CFDictionaryRef, error) {
	initLegacyCSymbols()
	if legacyANEValidateMLIRNetworkOnHost == nil {
		return 0, legacyANEValidateMLIRNetworkOnHostErr
	}
	return legacyANEValidateMLIRNetworkOnHost(arg0, arg1), nil
}

// ANEValidateNetworkCreateGenerateFailedGlobalIdentifier invokes the macOS 26.x
// C symbol when present, or returns an explicit unavailability error on macOS
// 27.2.1+ (where it was renamed to
// [ANECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier]).
func ANEValidateNetworkCreateGenerateFailedGlobalIdentifier(arg0 objectivec.Object) (corefoundation.CFDictionaryRef, error) {
	initLegacyCSymbols()
	if legacyANEValidateNetworkCreateGenerateFailedGlobalIdentifier == nil {
		return 0, legacyANEValidateNetworkCreateGenerateFailedGlobalIdentifierErr
	}
	return legacyANEValidateNetworkCreateGenerateFailedGlobalIdentifier(arg0), nil
}

// CloneIfWritableIsEncryptedModelCloneDirectory calls the legacy macOS 26.x
// selector when present; on macOS 27.2.1+ use
// [ANECloneHelperClass.CloneIfWritableIsEncryptedModelCloneDirectoryUseClone].
func (_ANECloneHelperClass ANECloneHelperClass) CloneIfWritableIsEncryptedModelCloneDirectory(writable objectivec.IObject, model bool, directory objectivec.IObject) objectivec.IObject {
	sel := objc.Sel("cloneIfWritable:isEncryptedModel:cloneDirectory:")
	if _ANECloneHelperClass.class == 0 || !objc.RespondsToSelector(objc.ID(_ANECloneHelperClass.class), sel) {
		return objectivec.Object{}
	}
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANECloneHelperClass.class), sel, writable, model, directory)
	return objectivec.Object{ID: rv}
}

// ObjectWithIOSurfaceNoRetainStartOffset calls the legacy macOS 26.x selector
// when present; removed on macOS 27.2.1+.
func (_ANEIOSurfaceObjectClass ANEIOSurfaceObjectClass) ObjectWithIOSurfaceNoRetainStartOffset(retain iosurface.IOSurfaceRef, offset objectivec.IObject) objectivec.IObject {
	sel := objc.Sel("objectWithIOSurfaceNoRetain:startOffset:")
	if _ANEIOSurfaceObjectClass.class == 0 || !objc.RespondsToSelector(objc.ID(_ANEIOSurfaceObjectClass.class), sel) {
		return objectivec.Object{}
	}
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEIOSurfaceObjectClass.class), sel, retain, offset)
	return objectivec.Object{ID: rv}
}

// NewANEModelWithModelAtURLSourceURLUUIDKeyIdentifierSourceCacheURLIdentifierModelAttributesStandardizeURLString_idGenerateNewStringIdMpsConstants
// calls the legacy macOS 26.x initializer when present; on macOS 27.2.1+ the
// selector was replaced by the 17-argument initializer.
func NewANEModelWithModelAtURLSourceURLUUIDKeyIdentifierSourceCacheURLIdentifierModelAttributesStandardizeURLString_idGenerateNewStringIdMpsConstants(url foundation.NSURL, url2 foundation.NSURL, uid objectivec.IObject, key objectivec.IObject, source int64, uRLIdentifier objectivec.IObject, attributes objectivec.IObject, url3 bool, string_id uint64, id bool, constants objectivec.IObject) ANEModel {
	sel := objc.Sel("initWithModelAtURL:sourceURL:UUID:key:identifierSource:cacheURLIdentifier:modelAttributes:standardizeURL:string_id:generateNewStringId:mpsConstants:")
	instance := GetANEModelClass().Alloc()
	if instance.ID == 0 {
		return ANEModel{}
	}
	if !objc.RespondsToSelector(instance.ID, sel) {
		objc.Send[struct{}](instance.ID, objc.Sel("release"))
		return ANEModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, sel, url, url2, uid, key, source, uRLIdentifier, attributes, url3, string_id, id, constants)
	return ANEModelFromID(rv)
}

// InitWithModelAtURLSourceURLUUIDKeyIdentifierSourceCacheURLIdentifierModelAttributesStandardizeURLString_idGenerateNewStringIdMpsConstants
// calls the legacy macOS 26.x initializer when present.
func (a ANEModel) InitWithModelAtURLSourceURLUUIDKeyIdentifierSourceCacheURLIdentifierModelAttributesStandardizeURLString_idGenerateNewStringIdMpsConstants(url foundation.NSURL, url2 foundation.NSURL, uid objectivec.IObject, key objectivec.IObject, source int64, uRLIdentifier objectivec.IObject, attributes objectivec.IObject, url3 bool, string_id uint64, id bool, constants objectivec.IObject) ANEModel {
	sel := objc.Sel("initWithModelAtURL:sourceURL:UUID:key:identifierSource:cacheURLIdentifier:modelAttributes:standardizeURL:string_id:generateNewStringId:mpsConstants:")
	if a.ID == 0 || !objc.RespondsToSelector(a.ID, sel) {
		return ANEModel{}
	}
	return objc.SendIfResponds[ANEModel](a.ID, sel, url, url2, uid, key, source, uRLIdentifier, attributes, url3, string_id, id, constants)
}

// UpdateModelAttributesStateProgramHandleIntermediateBufferHandleQueueDepth
// calls the legacy macOS 26.x selector when present; on macOS 27.2.1+ use
// [ANEModel.UpdateModelAttributesStateProgramHandleIntermediateBufferHandleQueueDepthNumInputsNumOutputs].
func (a ANEModel) UpdateModelAttributesStateProgramHandleIntermediateBufferHandleQueueDepth(attributes objectivec.IObject, state uint64, handle uint64, handle2 uint64, depth int8) {
	sel := objc.Sel("updateModelAttributes:state:programHandle:intermediateBufferHandle:queueDepth:")
	if a.ID == 0 || !objc.RespondsToSelector(a.ID, sel) {
		return
	}
	objc.SendIfResponds[struct{}](a.ID, sel, attributes, state, handle, handle2, depth)
}

// TrimmedModelPathTrimmedPath calls the legacy macOS 26.x selector when
// present; on macOS 27.2.1+ use [ANEStringsClass.TrimmedModelPathTrimmedPathOut].
func (_ANEStringsClass ANEStringsClass) TrimmedModelPathTrimmedPath(path objectivec.IObject, path2 *objc.ID) bool {
	if path2 == nil {
		return false
	}
	sel := objc.Sel("trimmedModelPath:trimmedPath:")
	if _ANEStringsClass.class == 0 || !objc.RespondsToSelector(objc.ID(_ANEStringsClass.class), sel) {
		return false
	}
	return objc.SendIfResponds[bool](objc.ID(_ANEStringsClass.class), sel, path, unsafe.Pointer(path2))
}

// Vm_tmpBaseDirectory calls the legacy macOS 26.x selector when present;
// removed on macOS 27.2.1+.
func (_ANEStringsClass ANEStringsClass) Vm_tmpBaseDirectory() objectivec.IObject {
	sel := objc.Sel("vm_tmpBaseDirectory")
	if _ANEStringsClass.class == 0 || !objc.RespondsToSelector(objc.ID(_ANEStringsClass.class), sel) {
		return objectivec.Object{}
	}
	rv := objc.SendIfResponds[objc.ID](objc.ID(_ANEStringsClass.class), sel)
	return objectivec.Object{ID: rv}
}

// CopyToIOSurfaceLengthIoSID calls the legacy macOS 26.x selector when present;
// on macOS 27.2.1+ use [ANEVirtualClient.CreateIOSurfaceWithDataLengthIoSID].
func (a ANEVirtualClient) CopyToIOSurfaceLengthIoSID(iOSurface objectivec.IObject, length uint64, sid *uint32) iosurface.IOSurfaceRef {
	sel := objc.Sel("copyToIOSurface:length:ioSID:")
	if a.ID == 0 || !objc.RespondsToSelector(a.ID, sel) {
		return 0
	}
	return objc.SendIfResponds[iosurface.IOSurfaceRef](a.ID, sel, iOSurface, length, unsafe.Pointer(sid))
}

// CopyToIOSurfaceSizeIoSID calls the legacy macOS 26.x selector when present;
// on macOS 27.2.1+ use [ANEVirtualClient.CreateIOSurfaceWithDataSizeIoSID].
func (a ANEVirtualClient) CopyToIOSurfaceSizeIoSID(iOSurface string, size uint64, sid *uint32) iosurface.IOSurfaceRef {
	sel := objc.Sel("copyToIOSurface:size:ioSID:")
	if a.ID == 0 || !objc.RespondsToSelector(a.ID, sel) {
		return 0
	}
	return objc.SendIfResponds[iosurface.IOSurfaceRef](a.ID, sel, unsafe.Pointer(unsafe.StringData(iOSurface+"\x00")), size, unsafe.Pointer(sid))
}

// ValidateNetworkCreateMLIRValidation_params calls the legacy macOS 26.x
// selector when present; on macOS 27.2.1+ use
// [ANEVirtualClient.CreateValidationResultForNetworkCreateMLIRValidation_params].
func (a ANEVirtualClient) ValidateNetworkCreateMLIRValidation_params(mlir uint64, validation_params corefoundation.CFDictionaryRef) corefoundation.CFDictionaryRef {
	sel := objc.Sel("validateNetworkCreateMLIR:validation_params:")
	if a.ID == 0 || !objc.RespondsToSelector(a.ID, sel) {
		return 0
	}
	return objc.SendIfResponds[corefoundation.CFDictionaryRef](a.ID, sel, mlir, validation_params)
}

// FreeModelFileIOSurfaces calls the legacy macOS 26.x selector when present;
// removed on macOS 27.2.1+.
func (_ANEVirtualClientClass ANEVirtualClientClass) FreeModelFileIOSurfaces(iOSurfaces corefoundation.CFArrayRef) {
	sel := objc.Sel("freeModelFileIOSurfaces:")
	if _ANEVirtualClientClass.class == 0 || !objc.RespondsToSelector(objc.ID(_ANEVirtualClientClass.class), sel) {
		return
	}
	objc.SendIfResponds[struct{}](objc.ID(_ANEVirtualClientClass.class), sel, iOSurfaces)
}

// GetCFDictionaryFromIOSurfaceDataLength calls the legacy macOS 26.x selector
// when present; on macOS 27.2.1+ use
// [ANEVirtualClientClass.CreateCFDictionaryFromIOSurfaceDataLength].
func (_ANEVirtualClientClass ANEVirtualClientClass) GetCFDictionaryFromIOSurfaceDataLength(iOSurface iosurface.IOSurfaceRef, length uint64) corefoundation.CFDictionaryRef {
	sel := objc.Sel("getCFDictionaryFromIOSurface:dataLength:")
	if _ANEVirtualClientClass.class == 0 || !objc.RespondsToSelector(objc.ID(_ANEVirtualClientClass.class), sel) {
		return 0
	}
	return objc.SendIfResponds[corefoundation.CFDictionaryRef](objc.ID(_ANEVirtualClientClass.class), sel, iOSurface, length)
}
