//go:build darwin

package coremlconfig

import (
	"testing"

	"github.com/tmc/apple/coreml"
)

func TestNewConfig(t *testing.T) {
	cfg := NewConfig()
	if cfg == nil {
		t.Fatal("NewConfig returned nil")
	}
	if got := cfg.ComputeUnits(); got != coreml.MLComputeUnitsAll {
		t.Errorf("default ComputeUnits = %v, want MLComputeUnitsAll", got)
	}
}

func TestConfigComputeUnits(t *testing.T) {
	cfg := NewConfig()
	cfg.SetComputeUnits(coreml.MLComputeUnitsCPUOnly)
	if got := cfg.ComputeUnits(); got != coreml.MLComputeUnitsCPUOnly {
		t.Errorf("ComputeUnits = %v, want MLComputeUnitsCPUOnly", got)
	}
}

func TestConfigDeviceMask(t *testing.T) {
	cfg := NewConfig()
	want := DeviceMaskCPU | DeviceMaskNeuralEngine
	cfg.SetDeviceMask(want)
	if got := cfg.DeviceMask(); got != want {
		t.Errorf("DeviceMask = %d, want %d", got, want)
	}
}

func TestConfigANECompilerOptions(t *testing.T) {
	cfg := NewConfig()
	cfg.SetANECompilerOptions("--fast-math")
	if got := cfg.ANECompilerOptions(); got != "--fast-math" {
		t.Errorf("ANECompilerOptions = %q, want %q", got, "--fast-math")
	}
}

func TestConfigPreparesLazily(t *testing.T) {
	cfg := NewConfig()
	cfg.SetPreparesLazily(true)
	if !cfg.PreparesLazily() {
		t.Error("PreparesLazily = false, want true")
	}
	cfg.SetPreparesLazily(false)
	if cfg.PreparesLazily() {
		t.Error("PreparesLazily = true, want false")
	}
}

func TestConfigRaw(t *testing.T) {
	cfg := NewConfig()
	raw := cfg.Raw()
	if raw.GetID() == 0 {
		t.Fatal("Raw() returned nil ID")
	}
}

func TestDeviceMaskConstants(t *testing.T) {
	if DeviceMaskCPU != 1 {
		t.Errorf("DeviceMaskCPU = %d, want 1", DeviceMaskCPU)
	}
	if DeviceMaskGPU != 2 {
		t.Errorf("DeviceMaskGPU = %d, want 2", DeviceMaskGPU)
	}
	if DeviceMaskNeuralEngine != 4 {
		t.Errorf("DeviceMaskNeuralEngine = %d, want 4", DeviceMaskNeuralEngine)
	}
}

func TestConfigNilAndZeroSafety(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  *Config
	}{
		{"nil", nil},
		{"zero", &Config{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.cfg.SetComputeUnits(coreml.MLComputeUnitsCPUOnly)
			if got := tc.cfg.ComputeUnits(); got != 0 {
				t.Errorf("ComputeUnits() = %v, want 0", got)
			}
			tc.cfg.SetFunctionName("main")
			if got := tc.cfg.FunctionName(); got != "" {
				t.Errorf("FunctionName() = %q, want empty", got)
			}
			tc.cfg.SetDeviceMask(DeviceMaskCPU)
			if got := tc.cfg.DeviceMask(); got != 0 {
				t.Errorf("DeviceMask() = %d, want 0", got)
			}
			tc.cfg.SetANECompilerOptions("--fast-math")
			if got := tc.cfg.ANECompilerOptions(); got != "" {
				t.Errorf("ANECompilerOptions() = %q, want empty", got)
			}
			if got := tc.cfg.NeuralEngineCompilerOptions(); got.ID != 0 {
				t.Errorf("NeuralEngineCompilerOptions().ID = %v, want 0", got.ID)
			}
			tc.cfg.SetPreparesLazily(true)
			if tc.cfg.PreparesLazily() {
				t.Error("PreparesLazily() = true, want false")
			}
			if got := tc.cfg.Raw(); got.ID != 0 {
				t.Errorf("Raw().ID = %v, want 0", got.ID)
			}
			tc.cfg.SetUsePrecompiledE5Bundle(true)
			if tc.cfg.UsePrecompiledE5Bundle() {
				t.Error("UsePrecompiledE5Bundle() = true, want false")
			}
			tc.cfg.SetSerializesMILTextForDebugging(true)
			if tc.cfg.SerializesMILTextForDebugging() {
				t.Error("SerializesMILTextForDebugging() = true, want false")
			}
			tc.cfg.SetPredictionConcurrencyHint(4)
			if got := tc.cfg.PredictionConcurrencyHint(); got != 0 {
				t.Errorf("PredictionConcurrencyHint() = %d, want 0", got)
			}
			tc.cfg.SetAllowsInstrumentation(true)
			if tc.cfg.AllowsInstrumentation() {
				t.Error("AllowsInstrumentation() = true, want false")
			}
			tc.cfg.SetProfilingOptions(1)
			if got := tc.cfg.ProfilingOptions(); got != 0 {
				t.Errorf("ProfilingOptions() = %d, want 0", got)
			}
			tc.cfg.SetRootModelURL(nil)
			if got := tc.cfg.RootModelURL(); got != nil {
				t.Errorf("RootModelURL() = %v, want nil", got)
			}
			tc.cfg.SetParentModelName("parent")
			if got := tc.cfg.ParentModelName(); got != "" {
				t.Errorf("ParentModelName() = %q, want empty", got)
			}
			tc.cfg.SetDynamicCallableFunctions(nil)
			if got := tc.cfg.DynamicCallableFunctions(); got != nil {
				t.Errorf("DynamicCallableFunctions() = %v, want nil", got)
			}
			tc.cfg.SetMutableMILWeightURLs(nil)
			if got := tc.cfg.MutableMILWeightURLs(); got != nil {
				t.Errorf("MutableMILWeightURLs() = %v, want nil", got)
			}
			tc.cfg.SetAllowFloat16AccumulationOnGPU(true)
			if tc.cfg.AllowFloat16AccumulationOnGPU() {
				t.Error("AllowFloat16AccumulationOnGPU() = true, want false")
			}
			tc.cfg.SetExperimentalMLE5EngineUsage(1)
			if got := tc.cfg.ExperimentalMLE5EngineUsage(); got != 0 {
				t.Errorf("ExperimentalMLE5EngineUsage() = %d, want 0", got)
			}
			tc.cfg.SetExperimentalMLE5BNNSGraphBackendUsage(1)
			if got := tc.cfg.ExperimentalMLE5BNNSGraphBackendUsage(); got != 0 {
				t.Errorf("ExperimentalMLE5BNNSGraphBackendUsage() = %d, want 0", got)
			}
			tc.cfg.SetExperimentalMLProgramEncryptedCacheUsage(1)
			if got := tc.cfg.ExperimentalMLProgramEncryptedCacheUsage(); got != 0 {
				t.Errorf("ExperimentalMLProgramEncryptedCacheUsage() = %d, want 0", got)
			}
		})
	}

	// Ensure SetRootModelURL(nil) does not panic on a live Config.
	live := NewConfig()
	live.SetRootModelURL(nil)
	if err := live.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := live.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if live.Raw().ID != 0 {
		t.Errorf("Raw().ID after Close = %v, want 0", live.Raw().ID)
	}
}
