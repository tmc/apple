//go:build darwin

package appleneuralengine

import (
	"errors"
	"strings"
	"testing"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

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

	// Available symbols across macOS 15/26/27 and macOS 27.2.1.
	for _, sym := range []string{
		"ANEGetValidateNetworkSupportedVersion",
		"_ANEDaemonInterface",
		"_ANEDaemonInterfacePrivate",
		"ANECreateValidationResultForMILNetworkOnHost",
		"ANECreateValidationResultForMLIRNetworkOnHost",
		"ANECreateValidationResultForNetworkCreateGenerateFailedGlobalIdentifier",
	} {
		if !SymbolAvailable(sym) {
			t.Errorf("SymbolAvailable(%q) = false, want true", sym)
		}
		if err := SymbolError(sym); err != nil {
			t.Errorf("SymbolError(%q) = %v, want nil", sym, err)
		}
	}

	// Unavailable macOS 26 renamed symbols and synthetic missing symbol.
	for _, sym := range []string{
		"ANEValidateMILNetworkOnHost",
		"ANEValidateMLIRNetworkOnHost",
		"ANEValidateNetworkCreateGenerateFailedGlobalIdentifier",
		"ANENonexistentSymbolForCompatTest",
	} {
		if SymbolAvailable(sym) {
			t.Errorf("SymbolAvailable(%q) = true, want false", sym)
		}
		err := SymbolError(sym)
		if err == nil {
			t.Errorf("SymbolError(%q) = nil, want unavailable error", sym)
		} else if !strings.Contains(err.Error(), "unavailable on this system") {
			t.Errorf("SymbolError(%q) = %q, want unavailable-on-this-system", sym, err.Error())
		}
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
