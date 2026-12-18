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
// legacy macOS 26.x C functions and ObjC selectors degrade safely without
// crashing when unavailable, and never invoke native selectors with dummy/null
// arguments when those selectors are present on older macOS hosts (e.g. macOS 15).
func TestLegacyMacOS26CompatUnavailableBehavior(t *testing.T) {
	if frameworkHandle == 0 {
		t.Fatal("AppleNeuralEngine framework handle is 0")
	}
	major := macOSMajorVersion(t)

	// 1. Legacy C symbols: check availability before calling with dummy args.
	for _, tc := range []struct {
		sym  string
		call func() error
	}{
		{
			sym: "ANEValidateMILNetworkOnHost",
			call: func() error {
				_, err := ANEValidateMILNetworkOnHost(0, 0)
				return err
			},
		},
		{
			sym: "ANEValidateMLIRNetworkOnHost",
			call: func() error {
				_, err := ANEValidateMLIRNetworkOnHost(0, 0)
				return err
			},
		},
		{
			sym: "ANEValidateNetworkCreateGenerateFailedGlobalIdentifier",
			call: func() error {
				_, err := ANEValidateNetworkCreateGenerateFailedGlobalIdentifier(objectivec.Object{})
				return err
			},
		},
	} {
		if !SymbolAvailable(tc.sym) {
			if err := tc.call(); err == nil || !strings.Contains(err.Error(), "unavailable on this system") {
				t.Errorf("%s err = %v, want unavailable-on-this-system error", tc.sym, err)
			}
		} else if major >= 27 {
			t.Errorf("legacy C symbol %s unexpectedly available on macOS %d", tc.sym, major)
		} else {
			t.Logf("macOS %d: legacy C symbol %s present on host; skipping dummy-arg call", major, tc.sym)
		}
	}

	// 2. Simulated unavailable ObjC dispatch (zero class wrappers, zero
	// receivers, and non-conforming NSObject instances) must return zero values
	// safely on every macOS version.
	t.Run("simulated_unavailable_dispatch", func(t *testing.T) {
		var outID objc.ID
		if got := (ANECloneHelperClass{}).CloneIfWritableIsEncryptedModelCloneDirectory(objectivec.Object{}, false, objectivec.Object{}); got != nil && got.GetID() != 0 {
			t.Errorf("zero ANECloneHelperClass.CloneIfWritable... = %#x, want 0", got.GetID())
		}
		if got := (ANEIOSurfaceObjectClass{}).ObjectWithIOSurfaceNoRetainStartOffset(0, objectivec.Object{}); got != nil && got.GetID() != 0 {
			t.Errorf("zero ANEIOSurfaceObjectClass.ObjectWithIOSurfaceNoRetain... = %#x, want 0", got.GetID())
		}
		if ok := (ANEStringsClass{}).TrimmedModelPathTrimmedPath(objectivec.Object{}, &outID); ok {
			t.Errorf("zero ANEStringsClass.TrimmedModelPathTrimmedPath = true, want false")
		}
		if ok := GetANEStringsClass().TrimmedModelPathTrimmedPath(objectivec.Object{}, nil); ok {
			t.Errorf("TrimmedModelPathTrimmedPath(nil) = true, want false")
		}
		if got := (ANEStringsClass{}).Vm_tmpBaseDirectory(); got != nil && got.GetID() != 0 {
			t.Errorf("zero ANEStringsClass.Vm_tmpBaseDirectory = %#x, want 0", got.GetID())
		}
		(ANEVirtualClientClass{}).FreeModelFileIOSurfaces(0)
		if ref := (ANEVirtualClientClass{}).GetCFDictionaryFromIOSurfaceDataLength(0, 0); ref != 0 {
			t.Errorf("zero ANEVirtualClientClass.GetCFDictionaryFromIOSurfaceDataLength = %#x, want 0", ref)
		}

		nsObjClass := objc.GetClass("NSObject")
		if nsObjClass == 0 {
			t.Fatal("NSObject class not found")
		}
		dummyID := objc.Send[objc.ID](objc.ID(nsObjClass), objc.Sel("new"))
		if dummyID == 0 {
			t.Fatal("failed to allocate NSObject")
		}
		t.Cleanup(func() {
			objc.Send[struct{}](dummyID, objc.Sel("release"))
		})

		for _, recv := range []struct {
			name string
			id   objc.ID
		}{
			{name: "zero_receiver", id: 0},
			{name: "non_conforming_object", id: dummyID},
		} {
			model := ANEModelFromID(recv.id)
			model.UpdateModelAttributesStateProgramHandleIntermediateBufferHandleQueueDepth(objectivec.Object{}, 0, 0, 0, 0)
			if m := model.InitWithModelAtURLSourceURLUUIDKeyIdentifierSourceCacheURLIdentifierModelAttributesStandardizeURLString_idGenerateNewStringIdMpsConstants(
				foundation.NSURL{}, foundation.NSURL{}, objectivec.Object{}, objectivec.Object{}, 0, objectivec.Object{}, objectivec.Object{}, false, 0, false, objectivec.Object{},
			); m.ID != 0 {
				t.Errorf("%s: ANEModel.InitWithModelAtURL... = %#x, want 0", recv.name, m.ID)
			}

			vc := ANEVirtualClientFromID(recv.id)
			var sid uint32
			if ref := vc.CopyToIOSurfaceLengthIoSID(objectivec.Object{}, 0, &sid); ref != 0 {
				t.Errorf("%s: CopyToIOSurfaceLengthIoSID = %#x, want 0", recv.name, ref)
			}
			if ref := vc.CopyToIOSurfaceSizeIoSID("", 0, &sid); ref != 0 {
				t.Errorf("%s: CopyToIOSurfaceSizeIoSID = %#x, want 0", recv.name, ref)
			}
			if ref := vc.ValidateNetworkCreateMLIRValidation_params(0, 0); ref != 0 {
				t.Errorf("%s: ValidateNetworkCreateMLIRValidation_params = %#x, want 0", recv.name, ref)
			}
		}
	})

	// 3. Live host selector checks: call with dummy args ONLY when absent on
	// the host; when present (e.g. macOS 15/26), use valid fixtures for safe
	// selectors and never pass null/placeholder handles to native code.
	classResponds := func(cls objc.Class, sel string) bool {
		return cls != 0 && objc.RespondsToSelector(objc.ID(cls), objc.Sel(sel))
	}
	instanceHasSel := func(cls objc.Class, sel string) bool {
		return cls != 0 && objectivec.Class_getInstanceMethod(cls, objectivec.SEL(objc.Sel(sel))) != 0
	}

	if !classResponds(GetANECloneHelperClass().Class(), "cloneIfWritable:isEncryptedModel:cloneDirectory:") {
		if got := GetANECloneHelperClass().CloneIfWritableIsEncryptedModelCloneDirectory(objectivec.Object{}, false, objectivec.Object{}); got != nil && got.GetID() != 0 {
			t.Errorf("CloneIfWritableIsEncryptedModelCloneDirectory = %#x, want 0", got.GetID())
		}
	} else if major >= 27 {
		t.Errorf("legacy selector +[_ANECloneHelper cloneIfWritable:isEncryptedModel:cloneDirectory:] unexpectedly present on macOS %d", major)
	}

	if !classResponds(GetANEIOSurfaceObjectClass().Class(), "objectWithIOSurfaceNoRetain:startOffset:") {
		if got := GetANEIOSurfaceObjectClass().ObjectWithIOSurfaceNoRetainStartOffset(0, objectivec.Object{}); got != nil && got.GetID() != 0 {
			t.Errorf("ObjectWithIOSurfaceNoRetainStartOffset = %#x, want 0", got.GetID())
		}
	} else if major >= 27 {
		t.Errorf("legacy selector +[_ANEIOSurfaceObject objectWithIOSurfaceNoRetain:startOffset:] unexpectedly present on macOS %d", major)
	}

	var outID objc.ID
	if !classResponds(GetANEStringsClass().Class(), "trimmedModelPath:trimmedPath:") {
		if ok := GetANEStringsClass().TrimmedModelPathTrimmedPath(objectivec.Object{}, &outID); ok {
			t.Errorf("TrimmedModelPathTrimmedPath = true, want false when selector is absent")
		}
	} else {
		if major >= 27 {
			t.Errorf("legacy selector +[_ANEStrings trimmedModelPath:trimmedPath:] unexpectedly present on macOS %d", major)
		}
		testURL := foundation.NewURLFileURLWithPath("/tmp/test/model.mil")
		if ok := GetANEStringsClass().TrimmedModelPathTrimmedPath(testURL, &outID); ok && outID == 0 {
			t.Errorf("TrimmedModelPathTrimmedPath returned true with outID == 0")
		}
	}

	if !classResponds(GetANEStringsClass().Class(), "vm_tmpBaseDirectory") {
		if got := GetANEStringsClass().Vm_tmpBaseDirectory(); got != nil && got.GetID() != 0 {
			t.Errorf("Vm_tmpBaseDirectory = %#x, want 0", got.GetID())
		}
	} else {
		if major >= 27 {
			t.Errorf("legacy selector +[_ANEStrings vm_tmpBaseDirectory] unexpectedly present on macOS %d", major)
		}
		if got := GetANEStringsClass().Vm_tmpBaseDirectory(); got == nil || got.GetID() == 0 {
			t.Errorf("Vm_tmpBaseDirectory = 0 on macOS %d where selector is present, want non-zero NSString", major)
		}
	}

	if !instanceHasSel(GetANEModelClass().Class(), "initWithModelAtURL:sourceURL:UUID:key:identifierSource:cacheURLIdentifier:modelAttributes:standardizeURL:string_id:generateNewStringId:mpsConstants:") {
		if m := NewANEModelWithModelAtURLSourceURLUUIDKeyIdentifierSourceCacheURLIdentifierModelAttributesStandardizeURLString_idGenerateNewStringIdMpsConstants(
			foundation.NSURL{}, foundation.NSURL{}, objectivec.Object{}, objectivec.Object{}, 0, objectivec.Object{}, objectivec.Object{}, false, 0, false, objectivec.Object{},
		); m.ID != 0 {
			t.Errorf("NewANEModelWithModelAtURL... = %#x, want 0", m.ID)
		}
	} else if major >= 27 {
		t.Errorf("legacy selector -[_ANEModel initWithModelAtURL:...mpsConstants:] unexpectedly present on macOS %d", major)
	}

	if !classResponds(GetANEVirtualClientClass().Class(), "freeModelFileIOSurfaces:") {
		GetANEVirtualClientClass().FreeModelFileIOSurfaces(0)
	} else if major >= 27 {
		t.Errorf("legacy selector +[_ANEVirtualClient freeModelFileIOSurfaces:] unexpectedly present on macOS %d", major)
	}

	if !classResponds(GetANEVirtualClientClass().Class(), "getCFDictionaryFromIOSurface:dataLength:") {
		if ref := GetANEVirtualClientClass().GetCFDictionaryFromIOSurfaceDataLength(0, 0); ref != 0 {
			t.Errorf("GetCFDictionaryFromIOSurfaceDataLength = %#x, want 0", ref)
		}
	} else if major >= 27 {
		t.Errorf("legacy selector +[_ANEVirtualClient getCFDictionaryFromIOSurface:dataLength:] unexpectedly present on macOS %d", major)
	}

	// Ensure Location type remains exported.
	var _ Location

	// Ensure all 5 legacy v0.7.2 methods remain on IANEModel and IANEVirtualClient.
	_ = IANEModel.InitWithModelAtURLSourceURLUUIDKeyIdentifierSourceCacheURLIdentifierModelAttributesStandardizeURLString_idGenerateNewStringIdMpsConstants
	_ = IANEModel.UpdateModelAttributesStateProgramHandleIntermediateBufferHandleQueueDepth
	_ = IANEVirtualClient.CopyToIOSurfaceLengthIoSID
	_ = IANEVirtualClient.CopyToIOSurfaceSizeIoSID
	_ = IANEVirtualClient.ValidateNetworkCreateMLIRValidation_params

	// Ensure CreateIOSurfaceWithWidth* uses the live runtime uint32 parameter types (v0.8.0+).
	var _ func(ANEIOSurfaceObjectClass, uint32, uint32, uint32) = func(c ANEIOSurfaceObjectClass, w, p, h uint32) {
		_ = c.CreateIOSurfaceWithWidthPixel_sizeHeight(w, p, h)
	}
	var _ func(ANEIOSurfaceObjectClass, uint32, uint32, uint32, uint32) = func(c ANEIOSurfaceObjectClass, w, p, h, b uint32) {
		_ = c.CreateIOSurfaceWithWidthPixel_sizeHeightBytesPerElement(w, p, h, b)
	}
}

// IANEInMemoryModelDescriptor remains a superset of the v0.7.2 method set
// while exposing newer selectors such as PerFileHashes (v0.8.0+).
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
	_ descriptorV072 = IANEInMemoryModelDescriptor(nil)
	_                = IANEInMemoryModelDescriptor.PerFileHashes
	_                = ANEInMemoryModelDescriptor.PerFileHashes
)
