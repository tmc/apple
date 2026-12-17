//go:build darwin

package appleneuralengine

import (
	"strings"
	"testing"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// TestLegacyMacOS26CompatUnavailableBehavior verifies that preserved v0.7.2
// legacy macOS 26.x C functions return explicit unavailability errors on
// macOS 27.2.1+ and preserved legacy ObjC selectors degrade safely without
// crashing.
func TestLegacyMacOS26CompatUnavailableBehavior(t *testing.T) {
	if frameworkHandle == 0 {
		t.Fatal("AppleNeuralEngine framework handle is 0")
	}

	if _, err := ANEValidateMILNetworkOnHost(0, 0); err == nil || !strings.Contains(err.Error(), "unavailable on this system") {
		t.Errorf("ANEValidateMILNetworkOnHost err = %v, want unavailable-on-this-system error", err)
	}
	if _, err := ANEValidateMLIRNetworkOnHost(0, 0); err == nil || !strings.Contains(err.Error(), "unavailable on this system") {
		t.Errorf("ANEValidateMLIRNetworkOnHost err = %v, want unavailable-on-this-system error", err)
	}
	if _, err := ANEValidateNetworkCreateGenerateFailedGlobalIdentifier(objectivec.Object{}); err == nil || !strings.Contains(err.Error(), "unavailable on this system") {
		t.Errorf("ANEValidateNetworkCreateGenerateFailedGlobalIdentifier err = %v, want unavailable-on-this-system error", err)
	}

	// Legacy ObjC class/instance selectors absent on macOS 27.2.1 must return
	// zero values without crashing.
	if got := GetANECloneHelperClass().CloneIfWritableIsEncryptedModelCloneDirectory(objectivec.Object{}, false, objectivec.Object{}); got != nil && got.GetID() != 0 {
		t.Errorf("CloneIfWritableIsEncryptedModelCloneDirectory = %#x, want 0", got.GetID())
	}
	if got := GetANEIOSurfaceObjectClass().ObjectWithIOSurfaceNoRetainStartOffset(0, objectivec.Object{}); got != nil && got.GetID() != 0 {
		t.Errorf("ObjectWithIOSurfaceNoRetainStartOffset = %#x, want 0", got.GetID())
	}
	var outID objc.ID
	if ok := GetANEStringsClass().TrimmedModelPathTrimmedPath(objectivec.Object{}, &outID); ok {
		t.Errorf("TrimmedModelPathTrimmedPath = true, want false on macOS 27.2.1")
	}
	if ok := GetANEStringsClass().TrimmedModelPathTrimmedPath(objectivec.Object{}, nil); ok {
		t.Errorf("TrimmedModelPathTrimmedPath(nil) = true, want false")
	}
	if got := GetANEStringsClass().Vm_tmpBaseDirectory(); got != nil && got.GetID() != 0 {
		t.Errorf("Vm_tmpBaseDirectory = %#x, want 0", got.GetID())
	}
	if m := NewANEModelWithModelAtURLSourceURLUUIDKeyIdentifierSourceCacheURLIdentifierModelAttributesStandardizeURLString_idGenerateNewStringIdMpsConstants(
		foundation.NSURL{}, foundation.NSURL{}, objectivec.Object{}, objectivec.Object{}, 0, objectivec.Object{}, objectivec.Object{}, false, 0, false, objectivec.Object{},
	); m.ID != 0 {
		t.Errorf("NewANEModelWithModelAtURL... = %#x, want 0", m.ID)
	}
	var zeroModel ANEModel
	zeroModel.UpdateModelAttributesStateProgramHandleIntermediateBufferHandleQueueDepth(objectivec.Object{}, 0, 0, 0, 0)
	if m := zeroModel.InitWithModelAtURLSourceURLUUIDKeyIdentifierSourceCacheURLIdentifierModelAttributesStandardizeURLString_idGenerateNewStringIdMpsConstants(
		foundation.NSURL{}, foundation.NSURL{}, objectivec.Object{}, objectivec.Object{}, 0, objectivec.Object{}, objectivec.Object{}, false, 0, false, objectivec.Object{},
	); m.ID != 0 {
		t.Errorf("ANEModel.InitWithModelAtURL... = %#x, want 0", m.ID)
	}

	var zeroVC ANEVirtualClient
	var sid uint32
	if ref := zeroVC.CopyToIOSurfaceLengthIoSID(objectivec.Object{}, 0, &sid); ref != 0 {
		t.Errorf("CopyToIOSurfaceLengthIoSID = %#x, want 0", ref)
	}
	if ref := zeroVC.CopyToIOSurfaceSizeIoSID("", 0, &sid); ref != 0 {
		t.Errorf("CopyToIOSurfaceSizeIoSID = %#x, want 0", ref)
	}
	if ref := zeroVC.ValidateNetworkCreateMLIRValidation_params(0, 0); ref != 0 {
		t.Errorf("ValidateNetworkCreateMLIRValidation_params = %#x, want 0", ref)
	}
	GetANEVirtualClientClass().FreeModelFileIOSurfaces(0)
	if ref := GetANEVirtualClientClass().GetCFDictionaryFromIOSurfaceDataLength(0, 0); ref != 0 {
		t.Errorf("GetCFDictionaryFromIOSurfaceDataLength = %#x, want 0", ref)
	}

	// Ensure Location type remains exported.
	var _ Location

	// Ensure all 5 legacy v0.7.2 methods remain on IANEModel and IANEVirtualClient.
	_ = IANEModel.InitWithModelAtURLSourceURLUUIDKeyIdentifierSourceCacheURLIdentifierModelAttributesStandardizeURLString_idGenerateNewStringIdMpsConstants
	_ = IANEModel.UpdateModelAttributesStateProgramHandleIntermediateBufferHandleQueueDepth
	_ = IANEVirtualClient.CopyToIOSurfaceLengthIoSID
	_ = IANEVirtualClient.CopyToIOSurfaceSizeIoSID
	_ = IANEVirtualClient.ValidateNetworkCreateMLIRValidation_params

	// Ensure CreateIOSurfaceWithWidth* preserves v0.7.2 int32 parameter types.
	var _ func(ANEIOSurfaceObjectClass, int32, int32, int32) = func(c ANEIOSurfaceObjectClass, w, p, h int32) {
		_ = c.CreateIOSurfaceWithWidthPixel_sizeHeight(w, p, h)
	}
	var _ func(ANEIOSurfaceObjectClass, int32, int32, int32, int32) = func(c ANEIOSurfaceObjectClass, w, p, h, b int32) {
		_ = c.CreateIOSurfaceWithWidthPixel_sizeHeightBytesPerElement(w, p, h, b)
	}
}

// A descriptor implemented against v0.7.2 must still satisfy the interface.
// The concrete wrapper also exposes the newer selector.
type descriptorV072 interface {
	objectivec.IObject
	HexStringIdentifier() objectivec.IObject
	IsEqualToInMemoryModelDescriptor(objectivec.IObject) bool
	IsMILModel() bool
	NetworkText() foundation.NSData
	NetworkTextHash() string
	OptionsPlist() foundation.NSData
	OptionsPlistHash() string
	Weights() foundation.INSDictionary
	WeightsHash() string
	InitWithNetworkTextWeightsOptionsPlistIsMILModel(objectivec.IObject, objectivec.IObject, objectivec.IObject, bool) ANEInMemoryModelDescriptor
}

var (
	_ IANEInMemoryModelDescriptor = descriptorV072(nil)
	_ descriptorV072              = IANEInMemoryModelDescriptor(nil)
	_                             = ANEInMemoryModelDescriptor.PerFileHashes
)
