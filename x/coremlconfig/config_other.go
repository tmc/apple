//go:build !darwin

package coremlconfig

import (
	"fmt"
	"time"
)

// Config wraps MLModelConfiguration with access to both public and
// private ANE compiler settings. Only functional on darwin.
type Config struct{}

// NewConfig creates a default model configuration targeting all compute units.
func NewConfig() *Config { return &Config{} }

// Close releases the underlying MLModelConfiguration.
func (c *Config) Close() error { return nil }

// SetComputeUnits sets which processing units the model may use.
func (c *Config) SetComputeUnits(_ int) {}

// ComputeUnits returns the current compute unit setting.
func (c *Config) ComputeUnits() int { return 0 }

// SetFunctionName selects which entry point of a multi-function model to load.
func (c *Config) SetFunctionName(_ string) {}

// FunctionName returns the selected entry point, empty for the default.
func (c *Config) FunctionName() string { return "" }

// DeviceMask bits for E5rtComputeDeviceTypeMask.
const (
	DeviceMaskCPU          uint64 = 1 << 0
	DeviceMaskGPU          uint64 = 1 << 1
	DeviceMaskNeuralEngine uint64 = 1 << 2
)

// SetDeviceMask sets the E5rt compute device type mask.
func (c *Config) SetDeviceMask(_ uint64) {}

// DeviceMask returns the E5rt compute device type mask.
func (c *Config) DeviceMask() uint64 { return 0 }

// SetANECompilerOptions sets the E5rt custom ANE compiler options string.
func (c *Config) SetANECompilerOptions(_ string) {}

// ANECompilerOptions returns the current E5rt custom ANE compiler options.
func (c *Config) ANECompilerOptions() string { return "" }

// NeuralEngineCompilerOptions returns the neural engine compiler options object.
func (c *Config) NeuralEngineCompilerOptions() any { return nil }

// SetPreparesLazily controls whether model preparation is deferred.
func (c *Config) SetPreparesLazily(_ bool) {}

// PreparesLazily returns whether lazy preparation is enabled.
func (c *Config) PreparesLazily() bool { return false }

// Raw returns the underlying MLModelConfiguration.
func (c *Config) Raw() any { return nil }

// SetPreferredMTLDevice routes GPU work to a specific Metal device.
func (c *Config) SetPreferredMTLDevice(_ any) {}

// SetUsePrecompiledE5Bundle controls whether the E5 precompiled bundle is used.
func (c *Config) SetUsePrecompiledE5Bundle(_ bool) {}

// UsePrecompiledE5Bundle returns whether the E5 precompiled bundle is used.
func (c *Config) UsePrecompiledE5Bundle() bool { return false }

// SetSerializesMILTextForDebugging enables MIL text serialization for debugging.
func (c *Config) SetSerializesMILTextForDebugging(_ bool) {}

// SerializesMILTextForDebugging returns whether MIL text debugging is enabled.
func (c *Config) SerializesMILTextForDebugging() bool { return false }

// SetPredictionConcurrencyHint sets the model preparation/prediction concurrency hint.
func (c *Config) SetPredictionConcurrencyHint(_ int64) {}

// PredictionConcurrencyHint returns the configured concurrency hint.
func (c *Config) PredictionConcurrencyHint() int64 { return 0 }

// SetAllowsInstrumentation enables private runtime instrumentation.
func (c *Config) SetAllowsInstrumentation(_ bool) {}

// AllowsInstrumentation reports whether instrumentation is enabled.
func (c *Config) AllowsInstrumentation() bool { return false }

// SetProfilingOptions sets private profiling flags.
func (c *Config) SetProfilingOptions(_ int64) {}

// ProfilingOptions returns the private profiling flags.
func (c *Config) ProfilingOptions() int64 { return 0 }

// SetRootModelURL sets the root model URL for nested-model loads.
func (c *Config) SetRootModelURL(_ any) {}

// RootModelURL returns the configured root model URL.
func (c *Config) RootModelURL() any { return nil }

// SetParentModelName sets the parent model name for nested-model loads.
func (c *Config) SetParentModelName(_ string) {}

// ParentModelName returns the configured parent model name.
func (c *Config) ParentModelName() string { return "" }

// SetDynamicCallableFunctions sets the private dynamic callable functions dictionary.
func (c *Config) SetDynamicCallableFunctions(_ any) {}

// DynamicCallableFunctions returns the private dynamic callable functions dictionary.
func (c *Config) DynamicCallableFunctions() any { return nil }

// SetMutableMILWeightURLs sets the private mutable MIL weight URL mapping.
func (c *Config) SetMutableMILWeightURLs(_ any) {}

// MutableMILWeightURLs returns the mutable MIL weight URL mapping.
func (c *Config) MutableMILWeightURLs() any { return nil }

// SetAllowFloat16AccumulationOnGPU toggles float16 accumulation for GPU execution.
func (c *Config) SetAllowFloat16AccumulationOnGPU(_ bool) {}

// AllowFloat16AccumulationOnGPU reports whether float16 GPU accumulation is enabled.
func (c *Config) AllowFloat16AccumulationOnGPU() bool { return false }

// SetExperimentalMLE5EngineUsage sets the experimental private engine usage mode.
func (c *Config) SetExperimentalMLE5EngineUsage(_ int64) {}

// ExperimentalMLE5EngineUsage returns the experimental private engine usage mode.
func (c *Config) ExperimentalMLE5EngineUsage() int64 { return 0 }

// SetExperimentalMLE5BNNSGraphBackendUsage sets the experimental BNNS graph backend mode.
func (c *Config) SetExperimentalMLE5BNNSGraphBackendUsage(_ int64) {}

// ExperimentalMLE5BNNSGraphBackendUsage returns the experimental BNNS graph backend mode.
func (c *Config) ExperimentalMLE5BNNSGraphBackendUsage() int64 { return 0 }

// SetExperimentalMLProgramEncryptedCacheUsage sets the experimental encrypted cache mode.
func (c *Config) SetExperimentalMLProgramEncryptedCacheUsage(_ int64) {}

// ExperimentalMLProgramEncryptedCacheUsage returns the experimental encrypted cache mode.
func (c *Config) ExperimentalMLProgramEncryptedCacheUsage() int64 { return 0 }

// ComputeDevice represents a target compute device for an operation.
type ComputeDevice int

const (
	DeviceUnknown      ComputeDevice = iota
	DeviceCPU                        // CPU execution
	DeviceGPU                        // GPU execution
	DeviceNeuralEngine               // Apple Neural Engine
)

func (d ComputeDevice) String() string {
	switch d {
	case DeviceCPU:
		return "CPU"
	case DeviceGPU:
		return "GPU"
	case DeviceNeuralEngine:
		return "ANE"
	default:
		return "unknown"
	}
}

// OperationPlan describes the planned execution for a single ML Program operation.
type OperationPlan struct {
	Name      string
	Device    ComputeDevice
	Cost      float64
	Supported []ComputeDevice
	Path      []string
	MilID     int64
}

// SupportState classifies a CoreML validation/support message.
type SupportState int64

// SupportStatePattern describes a matcher regex and the support state it maps to.
type SupportStatePattern struct {
	Regex string
	State SupportState
}

// Plan holds a loaded compute plan and its analyzed operations.
type Plan struct{}

// Analyzable reports whether the plan's operations could be read.
func (p *Plan) Analyzable() bool { return false }

// Unreadable returns why the plan's operations could not be read.
func (p *Plan) Unreadable() string { return "" }

// ComputeUnits selects which compute units a plan load targets.
type ComputeUnits int

const (
	ComputeUnitsDefault ComputeUnits = iota
	ComputeUnitsCPUOnly
	ComputeUnitsCPUAndGPU
	ComputeUnitsCPUAndNeuralEngine
	ComputeUnitsAll
)

func (u ComputeUnits) String() string {
	switch u {
	case ComputeUnitsDefault:
		return "default"
	case ComputeUnitsCPUOnly:
		return "CPUOnly"
	case ComputeUnitsCPUAndGPU:
		return "CPUAndGPU"
	case ComputeUnitsCPUAndNeuralEngine:
		return "CPUAndNeuralEngine"
	case ComputeUnitsAll:
		return "All"
	default:
		return fmt.Sprintf("ComputeUnits(%d)", int(u))
	}
}

// PlanOptions configures compute plan loading.
type PlanOptions struct {
	ComputeUnits ComputeUnits
	Timeout      time.Duration
}

// LoadPlan loads and analyzes a compute plan from a compiled .mlmodelc bundle.
func LoadPlan(_ string, _ PlanOptions) (*Plan, error) {
	return nil, fmt.Errorf("coremlconfig: only supported on darwin")
}

// RequestedComputeUnits reports the CoreML compute-unit selection applied to this plan.
func (p *Plan) RequestedComputeUnits() int { return 0 }

// Operations returns the analyzed operation plans.
func (p *Plan) Operations() []OperationPlan { return nil }

// ANEOperations returns only operations targeting the Neural Engine.
func (p *Plan) ANEOperations() []OperationPlan { return nil }

// GPUOperations returns only operations targeting the GPU.
func (p *Plan) GPUOperations() []OperationPlan { return nil }

// CPUOperations returns only operations targeting the CPU.
func (p *Plan) CPUOperations() []OperationPlan { return nil }

// ANEFraction returns the fraction of total estimated cost on the Neural Engine.
func (p *Plan) ANEFraction() float64 { return 0 }

// GPUFraction returns the fraction of total estimated cost on the GPU.
func (p *Plan) GPUFraction() float64 { return 0 }

// CPUFraction returns the fraction of total estimated cost on the CPU.
func (p *Plan) CPUFraction() float64 { return 0 }

// SupportsANE reports whether any operation lists the Neural Engine among its supported devices.
func (p *Plan) SupportsANE() bool { return false }

// SupportStateForValidationMessage classifies a CoreML validation message.
func SupportStateForValidationMessage(_ string) SupportState { return 0 }

// SupportStatePatterns returns the framework's current support-state regex patterns.
func SupportStatePatterns() []SupportStatePattern { return nil }
