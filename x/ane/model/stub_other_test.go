//go:build !darwin

package model

import "testing"

func TestNonDarwinGracefulDegradation(t *testing.T) {
	if _, err := Compile(CompileOptions{}); err == nil {
		t.Error("Compile: expected non-nil error on !darwin")
	}
	if _, _, err := CompileWithStats(CompileOptions{}); err == nil {
		t.Error("CompileWithStats: expected non-nil error on !darwin")
	}
	var k Kernel
	if err := k.Eval(); err == nil {
		t.Error("Kernel.Eval: expected non-nil error on !darwin")
	}
	if _, err := k.EvalWithStats(); err == nil {
		t.Error("Kernel.EvalWithStats: expected non-nil error on !darwin")
	}
	if _, err := k.EvalHWExecutionNS(); err == nil {
		t.Error("Kernel.EvalHWExecutionNS: expected non-nil error on !darwin")
	}
	if _, err := k.NewRequestPool(2); err == nil {
		t.Error("Kernel.NewRequestPool: expected non-nil error on !darwin")
	}
	if err := CopyOutputChannelsToInput(&k, 0, 0, &k, 0, 0, 1); err == nil {
		t.Error("CopyOutputChannelsToInput: expected non-nil error on !darwin")
	}
	if err := CopyOutputRangeToInput(&k, 0, 0, 0, &k, 0, 0, 0, 1, 1); err == nil {
		t.Error("CopyOutputRangeToInput: expected non-nil error on !darwin")
	}
	k.Close()
}
