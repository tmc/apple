//go:build darwin

package appleneuralengine

import (
	"errors"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

func macOSMajorVersion(t testing.TB) int {
	t.Helper()
	ver, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		t.Fatalf("sysctl kern.osproductversion: %v", err)
	}
	majorStr, _, _ := strings.Cut(strings.TrimSpace(ver), ".")
	major, err := strconv.Atoi(majorStr)
	if err != nil {
		t.Fatalf("parse macOS major version from %q: %v", ver, err)
	}
	return major
}

func TestModelWithMILTextWeightsOptionsPlistIsMILModelFallback(t *testing.T) {
	if frameworkHandle == 0 {
		t.Fatal("AppleNeuralEngine framework handle is 0")
	}

	descClass := GetANEInMemoryModelDescriptorClass()
	if descClass.Class() == 0 {
		t.Fatal("_ANEInMemoryModelDescriptor class not found")
	}

	milText := foundation.NewDataFromBytes([]byte("program(1.3) {}"))
	weights := foundation.NewDictionary()

	descObj := descClass.ModelWithMILTextWeightsOptionsPlistIsMILModel(milText, weights, nil, true)
	if descObj == nil || descObj.GetID() == 0 {
		t.Fatal("ModelWithMILTextWeightsOptionsPlistIsMILModel returned nil/zero descriptor")
	}
	desc := ANEInMemoryModelDescriptorFromID(descObj.GetID())
	if !desc.IsMILModel() {
		t.Errorf("descriptor IsMILModel() = false, want true")
	}

	// Nil inputs must degrade cleanly to a zero object without crashing.
	nilDesc := descClass.ModelWithMILTextWeightsOptionsPlistIsMILModel(objectivec.Object{}, objectivec.Object{}, objectivec.Object{}, true)
	if nilDesc != nil && nilDesc.GetID() != 0 {
		t.Errorf("ModelWithMILTextWeightsOptionsPlistIsMILModel(nil, ...) = %#x, want 0", nilDesc.GetID())
	}

	// Zero-value class simulates a missing class on an older/incompatible OS.
	var missingClass ANEInMemoryModelDescriptorClass
	got := missingClass.ModelWithMILTextWeightsOptionsPlistIsMILModel(objectivec.Object{}, objectivec.Object{}, objectivec.Object{}, true)
	if got != nil && got.GetID() != 0 {
		t.Errorf("zero-value class returned %#x, want 0", got.GetID())
	}
}

func TestProtocolErrorMethodsMissingSelectorSafety(t *testing.T) {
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

	for _, tc := range []struct {
		name string
		id   objc.ID
	}{
		{name: "non_conforming_object", id: dummyID},
		{name: "zero_receiver", id: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dp := ETDataProviderObjectFromID(tc.id)
			if obj, err := dp.DataPointAtIndexError(0); err == nil {
				t.Errorf("DataPointAtIndexError() = (%v, nil), want unrecognized selector error", obj)
			} else if !errors.Is(err, objc.ErrUnrecognizedSelector) || !strings.Contains(err.Error(), "dataPointAtIndex:error:") {
				t.Errorf("DataPointAtIndexError() err = %v, want ErrUnrecognizedSelector for dataPointAtIndex:error:", err)
			}

			ctx := ETTaskContextObjectFromID(tc.id)
			if obj, err := ctx.DoInferenceOnDataError(objectivec.Object{}); err == nil {
				t.Errorf("DoInferenceOnDataError() = (%v, nil), want unrecognized selector error", obj)
			} else if !errors.Is(err, objc.ErrUnrecognizedSelector) || !strings.Contains(err.Error(), "doInferenceOnData:error:") {
				t.Errorf("DoInferenceOnDataError() err = %v, want ErrUnrecognizedSelector for doInferenceOnData:error:", err)
			}

			if ok, err := ctx.SaveNetworkInplaceError(objectivec.Object{}, false); ok || err == nil {
				t.Errorf("SaveNetworkInplaceError() = (%v, %v), want (false, unrecognized selector error)", ok, err)
			} else if !errors.Is(err, objc.ErrUnrecognizedSelector) || !strings.Contains(err.Error(), "saveNetwork:inplace:error:") {
				t.Errorf("SaveNetworkInplaceError() err = %v, want ErrUnrecognizedSelector for saveNetwork:inplace:error:", err)
			}

			if ok, err := ctx.SetTensorNamedWithValueError(objectivec.Object{}, objectivec.Object{}); ok || err == nil {
				t.Errorf("SetTensorNamedWithValueError() = (%v, %v), want (false, unrecognized selector error)", ok, err)
			} else if !errors.Is(err, objc.ErrUnrecognizedSelector) || !strings.Contains(err.Error(), "setTensorNamed:withValue:error:") {
				t.Errorf("SetTensorNamedWithValueError() err = %v, want ErrUnrecognizedSelector for setTensorNamed:withValue:error:", err)
			}
		})
	}
}

func TestCSymbolAvailabilityAndSimulatedUnavailable(t *testing.T) {
	if frameworkHandle == 0 {
		t.Fatal("AppleNeuralEngine framework handle is 0")
	}

	major := macOSMajorVersion(t)

	// Baseline symbols required across macOS 15/26/27+.
	for _, sym := range []string{
		"ANEGetValidateNetworkSupportedVersion",
		"_ANEDaemonInterface",
		"_ANEDaemonInterfacePrivate",
	} {
		if !SymbolAvailable(sym) {
			t.Errorf("SymbolAvailable(%q) = false, want true", sym)
		}
		if err := SymbolError(sym); err != nil {
			t.Errorf("SymbolError(%q) = %v, want nil", sym, err)
		}
	}

	// macOS 27+ validation C symbols: required on macOS 27+, capability-checked
	// on older macOS releases such as macOS 15.
	for _, sym := range []string{
		"ANECreateValidationResultForMILNetworkOnHost",
		"ANECreateValidationResultForMLIRNetworkOnHost",
		"ANECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier",
	} {
		avail := SymbolAvailable(sym)
		err := SymbolError(sym)
		if major >= 27 {
			if !avail {
				t.Errorf("SymbolAvailable(%q) = false, want true on macOS %d", sym, major)
			}
			if err != nil {
				t.Errorf("SymbolError(%q) = %v, want nil on macOS %d", sym, err, major)
			}
			continue
		}
		if avail != (err == nil) {
			t.Errorf("SymbolAvailable(%q) = %v inconsistent with SymbolError = %v", sym, avail, err)
		}
		if !avail && !strings.Contains(err.Error(), "unavailable on this system") {
			t.Errorf("SymbolError(%q) = %q, want unavailable-on-this-system", sym, err.Error())
		}
		if !avail {
			t.Logf("macOS %d: newer validation symbol %s absent as expected", major, sym)
		}
	}

	// Renamed macOS 26 symbols: absent on macOS 15 and macOS 27+, capability-checked on macOS 26.
	for _, sym := range []string{
		"ANEValidateMILNetworkOnHost",
		"ANEValidateMLIRNetworkOnHost",
		"ANEValidateNetworkCreateGenerateFailedGlobalIdentifier",
	} {
		avail := SymbolAvailable(sym)
		err := SymbolError(sym)
		if major != 26 {
			if avail {
				t.Errorf("SymbolAvailable(%q) = true, want false on macOS %d", sym, major)
			}
			if err == nil {
				t.Errorf("SymbolError(%q) = nil, want unavailable error", sym)
			} else if !strings.Contains(err.Error(), "unavailable on this system") {
				t.Errorf("SymbolError(%q) = %q, want unavailable-on-this-system", sym, err.Error())
			}
		} else if avail != (err == nil) {
			t.Errorf("SymbolAvailable(%q) = %v inconsistent with SymbolError = %v", sym, avail, err)
		}
	}

	// Synthetic missing symbol must always be unavailable.
	const missingSym = "ANENonexistentSymbolForCompatTest"
	if SymbolAvailable(missingSym) {
		t.Errorf("SymbolAvailable(%q) = true, want false", missingSym)
	}
	if err := SymbolError(missingSym); err == nil {
		t.Errorf("SymbolError(%q) = nil, want unavailable error", missingSym)
	} else if !strings.Contains(err.Error(), "unavailable on this system") {
		t.Errorf("SymbolError(%q) = %q, want unavailable-on-this-system", missingSym, err.Error())
	}

	// Simulated unavailable macOS 27.2.1 symbol (e.g. running on macOS 15 or 26).
	t.Run("simulated_missing_symbol_call", func(t *testing.T) {
		origSym := _aNECreateValidationResultForMILNetworkOnHostSymbol
		origErr := _aNECreateValidationResultForMILNetworkOnHostErr
		t.Cleanup(func() {
			_aNECreateValidationResultForMILNetworkOnHostSymbol = origSym
			_aNECreateValidationResultForMILNetworkOnHostErr = origErr
		})
		_aNECreateValidationResultForMILNetworkOnHostSymbol = 0
		_aNECreateValidationResultForMILNetworkOnHostErr = missingSymbolError("ANECreateValidationResultForMILNetworkOnHost", "27.2", nil)

		got, err := ANECreateValidationResultForMILNetworkOnHost(0, 0)
		if got != 0 || err == nil {
			t.Fatalf("ANECreateValidationResultForMILNetworkOnHost() = (%v, %v), want (0, error)", got, err)
		}
		if !strings.Contains(err.Error(), "unavailable on this system") || !strings.Contains(err.Error(), "27.2") {
			t.Errorf("err = %q, want unavailable error mentioning macOS 27.2", err.Error())
		}
	})

	t.Run("simulated_missing_registered_func", func(t *testing.T) {
		origFn := _aNECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier
		origErr := _aNECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifierErr
		t.Cleanup(func() {
			_aNECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier = origFn
			_aNECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifierErr = origErr
		})
		_aNECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier = nil
		_aNECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifierErr = nil

		got, err := ANECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier(objectivec.Object{})
		if got != 0 || err == nil {
			t.Fatalf("ANECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier() = (%v, %v), want (0, error)", got, err)
		}
		if !strings.Contains(err.Error(), "unavailable on this system") {
			t.Errorf("err = %q, want unavailable-on-this-system", err.Error())
		}
	})

	t.Run("simulated_unloaded_framework", func(t *testing.T) {
		origHandle := frameworkHandle
		origSym := _aNEGetValidateNetworkSupportedVersionSymbol
		origErr := _aNEGetValidateNetworkSupportedVersionErr
		t.Cleanup(func() {
			frameworkHandle = origHandle
			_aNEGetValidateNetworkSupportedVersionSymbol = origSym
			_aNEGetValidateNetworkSupportedVersionErr = origErr
		})
		frameworkHandle = 0
		_aNEGetValidateNetworkSupportedVersionSymbol = 0
		_aNEGetValidateNetworkSupportedVersionErr = nil

		if SymbolAvailable("ANEGetValidateNetworkSupportedVersion") {
			t.Errorf("SymbolAvailable() = true with frameworkHandle=0, want false")
		}
		if _, err := SymbolAddress("ANEGetValidateNetworkSupportedVersion"); err == nil || !strings.Contains(err.Error(), "framework could not be loaded") {
			t.Errorf("SymbolAddress() err = %v, want framework-could-not-be-loaded error", err)
		}
		var fn func() uint32
		if err := BindFunc(&fn, "ANEGetValidateNetworkSupportedVersion"); err == nil || !strings.Contains(err.Error(), "framework could not be loaded") {
			t.Errorf("BindFunc() err = %v, want framework-could-not-be-loaded error", err)
		}
		if _, err := ANEGetValidateNetworkSupportedVersion(); err == nil || !strings.Contains(err.Error(), "framework could not be loaded") {
			t.Errorf("ANEGetValidateNetworkSupportedVersion() err = %v, want framework-could-not-be-loaded error", err)
		}
	})
}

func TestVersionSkewedClassesZeroValueSafety(t *testing.T) {
	// Zero-value class wrappers simulate macOS 27.2-only classes on macOS 15/26.
	if got := (ANECompileFlavorPolicyClass{}).Alloc(); got.GetID() != 0 {
		t.Errorf("ANECompileFlavorPolicyClass{}.Alloc() = %#x, want 0", got.GetID())
	}
	if got := (ANEDebugUtilsClass{}).Alloc(); got.GetID() != 0 {
		t.Errorf("ANEDebugUtilsClass{}.Alloc() = %#x, want 0", got.GetID())
	}
	if got := (ANEIntermediateTensorClass{}).Alloc(); got.GetID() != 0 {
		t.Errorf("ANEIntermediateTensorClass{}.Alloc() = %#x, want 0", got.GetID())
	}
	if got := (ANEProgramProcedurePrivClass{}).Alloc(); got.GetID() != 0 {
		t.Errorf("ANEProgramProcedurePrivClass{}.Alloc() = %#x, want 0", got.GetID())
	}
	if got := (ANETensorDebugHelperClass{}).Alloc(); got.GetID() != 0 {
		t.Errorf("ANETensorDebugHelperClass{}.Alloc() = %#x, want 0", got.GetID())
	}
	if ok, err := (ANETensorDebugHelperClass{}).ValidateDebugInfoFileError(objectivec.Object{}); ok || err == nil {
		t.Errorf("ANETensorDebugHelperClass{}.ValidateDebugInfoFileError() = (%v, %v), want (false, non-nil error)", ok, err)
	}

	// Zero-value ANEInMemoryModel returns explicit errors without panicking.
	var zeroModel ANEInMemoryModel
	if ok, err := zeroModel.CompileWithQoSOptionsError(0, objectivec.Object{}); ok || err == nil {
		t.Errorf("zero ANEInMemoryModel.CompileWithQoSOptionsError() = (%v, %v), want (false, non-nil error)", ok, err)
	}
	if ok, err := zeroModel.LoadWithQoSOptionsError(0, objectivec.Object{}); ok || err == nil {
		t.Errorf("zero ANEInMemoryModel.LoadWithQoSOptionsError() = (%v, %v), want (false, non-nil error)", ok, err)
	}
	if ok, err := zeroModel.UnloadWithQoSError(0); ok || err == nil {
		t.Errorf("zero ANEInMemoryModel.UnloadWithQoSError() = (%v, %v), want (false, non-nil error)", ok, err)
	}
}
