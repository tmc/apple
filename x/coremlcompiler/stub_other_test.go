//go:build !darwin

package coremlcompiler

import "testing"

func TestNonDarwinGracefulDegradation(t *testing.T) {
	if _, err := CompileMLModelAtURL("nonexistent.mlpackage"); err == nil {
		t.Error("CompileMLModelAtURL: expected non-nil error on !darwin")
	}
	if _, err := LoadCoreMLModel("nonexistent.mlmodelc"); err == nil {
		t.Error("LoadCoreMLModel: expected non-nil error on !darwin")
	}
	var m CoreMLModel
	if _, err := m.Predict(nil, "out"); err == nil {
		t.Error("CoreMLModel.Predict: expected non-nil error on !darwin")
	}
	m.Close()
}
