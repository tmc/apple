//go:build darwin

// Copyright 2026 The tmc/apple Authors. All rights reserved.

package coreml_test

import (
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/private/coreml"
)

// Compile-time external consumer checks for SvmModel and
// MLTaskStateTransitionDelegateConfig.
var (
	// SvmModel.Field5 corresponds to libsvm's `double **sv_coef` (ObjC encoding `^^d`).
	_ **float64 = coreml.SvmModel{}.Field5

	// Keyed literals for MLTaskStateTransitionDelegateConfig remain source-compatible
	// with v0.7.5 callers that only set OnCancellation or use the zero value.
	_ = coreml.MLTaskStateTransitionDelegateConfig{}
	_ = coreml.MLTaskStateTransitionDelegateConfig{
		OnCancellation: func() {},
	}
	_ = coreml.MLTaskStateTransitionDelegateConfig{
		OnCancellation:              func() {},
		OnCompletionWithTaskContext: func(objectivec.IObject) {},
		OnFailureWithTaskContext:    func(objectivec.IObject) {},
		OnResumptionWithTaskContext: func(objectivec.IObject) {},
		OnSuspensionWithTaskContext: func(objectivec.IObject) {},
	}

	// Constructor signatures accepting *SvmModel remain usable by external callers.
	_ func(*coreml.SvmModel, bool, bool, uint64) coreml.MLSVREngine                     = coreml.NewMLSVREngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSize
	_ func(*coreml.SvmModel, bool, bool, uint64, objectivec.IObject) coreml.MLSVMEngine = coreml.NewMLSVMEngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSizeClassLabels
)

// TestSvmModelNativeABI verifies that coreml.SvmModel matches the native libsvm
// struct svm_model layout reported by the live CoreML Objective-C runtime,
// specifically confirming that Field5 (sv_coef) is **float64 (`^^d`), not *float64 (`^d`).
func TestSvmModelNativeABI(t *testing.T) {
	// Verify the live CoreML runtime type encoding of svm_model on both
	// MLSVREngine and MLSVMEngine initializers.
	const wantStructEnc = "{svm_model={svm_parameter=iiidddddi^i^dddii}ii^^{svm_node}^^d^d^d^d^i^i^ii}"

	cases := []struct {
		className string
		selector  string
	}{
		{"MLSVREngine", "initWithSVMModel:freeOnDealloc:isInputSizeLowerBoundOnly:inputSize:"},
		{"MLSVMEngine", "initWithSVMModel:freeOnDealloc:isInputSizeLowerBoundOnly:inputSize:classLabels:"},
	}
	for _, tc := range cases {
		cls := objc.GetClass(tc.className)
		if cls == 0 {
			t.Fatalf("objc.GetClass(%q) returned 0", tc.className)
		}
		method := objectivec.Class_getInstanceMethod(cls, objectivec.SEL(objc.Sel(tc.selector)))
		if method == 0 {
			t.Fatalf("-[%s %s] not found in live CoreML runtime", tc.className, tc.selector)
		}
		encPtr := objectivec.Method_getTypeEncoding(method)
		if encPtr == nil {
			t.Fatalf("method_getTypeEncoding returned nil for -[%s %s]", tc.className, tc.selector)
		}
		enc := objc.GoString(encPtr)
		if !strings.Contains(enc, wantStructEnc) {
			t.Errorf("-[%s %s] encoding = %q, want it to contain %q", tc.className, tc.selector, enc, wantStructEnc)
		}
	}

	// Verify Go struct field types and pointer-depth ABI layout.
	typ := reflect.TypeFor[coreml.SvmModel]()
	if typ.NumField() != 12 {
		t.Fatalf("SvmModel has %d fields, want 12", typ.NumField())
	}
	f5, ok := typ.FieldByName("Field5")
	if !ok {
		t.Fatal("SvmModel.Field5 missing")
	}
	if f5.Type != reflect.TypeFor[**float64]() {
		t.Errorf("SvmModel.Field5 type = %v, want **float64", f5.Type)
	}

	// Verify pointer-sized alignment between Field4 (struct svm_node **SV) and
	// Field5 (double **sv_coef) and Field6 (double *rho).
	var m coreml.SvmModel
	ptrSize := unsafe.Sizeof(uintptr(0))
	if got := unsafe.Offsetof(m.Field5) - unsafe.Offsetof(m.Field4); got != ptrSize {
		t.Errorf("offset(Field5)-offset(Field4) = %d, want %d", got, ptrSize)
	}
	if got := unsafe.Offsetof(m.Field6) - unsafe.Offsetof(m.Field5); got != ptrSize {
		t.Errorf("offset(Field6)-offset(Field5) = %d, want %d", got, ptrSize)
	}

	// Verify SvmNode layout: { int index; double value; } -> 16 bytes on 64-bit.
	var node coreml.SvmNode
	if got := unsafe.Sizeof(node); got != 16 {
		t.Errorf("sizeof(SvmNode) = %d, want 16", got)
	}
	if got := unsafe.Offsetof(node.Field2); got != 8 {
		t.Errorf("offsetof(SvmNode.Field2) = %d, want 8", got)
	}

	// Verify an external caller can populate Field5 as a real double** matrix.
	row0 := []float64{1.25, -0.5}
	rowPtrs := []*float64{&row0[0]}
	m.Field5 = &rowPtrs[0]
	if **m.Field5 != 1.25 {
		t.Errorf("**SvmModel.Field5 = %v, want 1.25", **m.Field5)
	}
}

// TestMLTaskStateTransitionDelegateConfigCompat verifies keyed-literal consumer
// compatibility, selective Objective-C selector registration, and callback
// dispatch for MLTaskStateTransitionDelegateConfig.
func TestMLTaskStateTransitionDelegateConfigCompat(t *testing.T) {
	// Document and assert the 5 exported callback fields matching the 5
	// required MLTaskStateTransitionDelegate protocol methods. Because all
	// fields are exported, keyed literals remain compatible while 1-element
	// positional literals (MLTaskStateTransitionDelegateConfig{fn}) do not
	// compile against this 5-field struct.
	cfgType := reflect.TypeFor[coreml.MLTaskStateTransitionDelegateConfig]()
	wantFields := []string{
		"OnCancellation",
		"OnCompletionWithTaskContext",
		"OnFailureWithTaskContext",
		"OnResumptionWithTaskContext",
		"OnSuspensionWithTaskContext",
	}
	if cfgType.NumField() != len(wantFields) {
		t.Fatalf("MLTaskStateTransitionDelegateConfig has %d fields, want %d", cfgType.NumField(), len(wantFields))
	}
	for i, wantName := range wantFields {
		f := cfgType.Field(i)
		if f.Name != wantName {
			t.Errorf("field[%d] = %q, want %q", i, f.Name, wantName)
		}
		if !f.IsExported() {
			t.Errorf("field %q is not exported", f.Name)
		}
	}

	// v0.7.5-style keyed literal setting only OnCancellation must still only
	// register onCancellation and leave the 4 new selectors unregistered.
	cancelled := false
	delCancel := coreml.NewMLTaskStateTransitionDelegate(coreml.MLTaskStateTransitionDelegateConfig{
		OnCancellation: func() {
			cancelled = true
		},
	})
	if delCancel.ID == 0 {
		t.Fatal("NewMLTaskStateTransitionDelegate returned nil ID")
	}
	if !delCancel.RespondsToSelector(objc.Sel("onCancellation")) {
		t.Error("delegate should respond to onCancellation")
	}
	for _, sel := range []string{
		"onCompletionWithTaskContext:",
		"onFailureWithTaskContext:",
		"onResumptionWithTaskContext:",
		"onSuspensionWithTaskContext:",
	} {
		if delCancel.RespondsToSelector(objc.Sel(sel)) {
			t.Errorf("OnCancellation-only delegate should not respond to %s", sel)
		}
	}
	delCancel.OnCancellation()
	if !cancelled {
		t.Error("OnCancellation callback was not invoked")
	}

	// New callback fields work selectively via keyed literal as well.
	completed := false
	delComplete := coreml.NewMLTaskStateTransitionDelegate(coreml.MLTaskStateTransitionDelegateConfig{
		OnCompletionWithTaskContext: func(objectivec.IObject) {
			completed = true
		},
	})
	if delComplete.RespondsToSelector(objc.Sel("onCancellation")) {
		t.Error("OnCompletionWithTaskContext-only delegate should not respond to onCancellation")
	}
	if !delComplete.RespondsToSelector(objc.Sel("onCompletionWithTaskContext:")) {
		t.Error("delegate should respond to onCompletionWithTaskContext:")
	}
	delComplete.OnCompletionWithTaskContext(nil)
	if !completed {
		t.Error("OnCompletionWithTaskContext callback was not invoked")
	}
}
