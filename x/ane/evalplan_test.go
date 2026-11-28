//go:build darwin

package ane

import (
	"testing"
)

func TestMultiSurfaceEvalPlanLifecycleAndDoubleClose(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	m, err := compileIdentity(t, c, 4, 4)
	if err != nil {
		t.Fatalf("compileIdentity: %v", err)
	}
	defer m.Close()

	inBindings := m.inputBindings()
	outBindings := m.outputBindings()

	// Exercise repeated plan creation/eval/close inside autorelease pools,
	// including shared-event plans where autoreleased objects were previously
	// over-released on Close().
	for i := range 10 {
		func() {
			defer drainPool(newPool())

			cfg := DefaultMultiSurfaceEvalPlanConfig()
			if i%2 == 1 {
				cfg.EnableMetalSignal = true
				cfg.EnableMetalWait = true
				cfg.WaitValue = uint64(i + 1)
				cfg.SignalValue = uint64(i + 1)
			}

			plan, err := NewMultiSurfaceEvalPlan(m, inBindings, outBindings, cfg)
			if err != nil {
				t.Fatalf("iter %d: NewMultiSurfaceEvalPlan: %v", i, err)
			}

			if !cfg.EnableMetalWait && !cfg.EnableMetalSignal {
				if err := plan.Eval(); err != nil {
					plan.Close()
					t.Fatalf("iter %d: plan.Eval: %v", i, err)
				}
			}

			if err := plan.Close(); err != nil {
				t.Fatalf("iter %d: first Close: %v", i, err)
			}
			// Double-close must be a safe no-op.
			if err := plan.Close(); err != nil {
				t.Fatalf("iter %d: second Close: %v", i, err)
			}
		}()
	}
}

func TestModelBoundsChecks(t *testing.T) {
	var m Model

	if got := m.InputSurface(-1); got != 0 {
		t.Errorf("InputSurface(-1) = %v, want 0", got)
	}
	if got := m.OutputSurface(-1); got != 0 {
		t.Errorf("OutputSurface(-1) = %v, want 0", got)
	}
	if got := m.InputAllocSize(-1); got != 0 {
		t.Errorf("InputAllocSize(-1) = %d, want 0", got)
	}
	if got := m.OutputAllocSize(-1); got != 0 {
		t.Errorf("OutputAllocSize(-1) = %d, want 0", got)
	}
	if got := m.InputChannels(-1); got != 0 {
		t.Errorf("InputChannels(-1) = %d, want 0", got)
	}
	if got := m.OutputChannels(-1); got != 0 {
		t.Errorf("OutputChannels(-1) = %d, want 0", got)
	}
	if got := m.Spatial(-1); got != 0 {
		t.Errorf("Spatial(-1) = %d, want 0", got)
	}
	if got := m.InputName(-1); got != "" {
		t.Errorf("InputName(-1) = %q, want empty", got)
	}
	if got := m.OutputName(-1); got != "" {
		t.Errorf("OutputName(-1) = %q, want empty", got)
	}
	if got := m.InputSymbol(-1); got != "" {
		t.Errorf("InputSymbol(-1) = %q, want empty", got)
	}
	if got := m.OutputSymbol(-1); got != "" {
		t.Errorf("OutputSymbol(-1) = %q, want empty", got)
	}
	if got := m.InputSymbolIndex(-1); got != -1 {
		t.Errorf("InputSymbolIndex(-1) = %d, want -1", got)
	}
	if got := m.OutputSymbolIndex(-1); got != -1 {
		t.Errorf("OutputSymbolIndex(-1) = %d, want -1", got)
	}
	if err := m.WriteInput(-1, nil); err == nil {
		t.Errorf("WriteInput(-1) = nil, want error")
	}
	if err := m.ReadOutput(-1, nil); err == nil {
		t.Errorf("ReadOutput(-1) = nil, want error")
	}
	if err := m.WriteInputF32(-1, nil); err == nil {
		t.Errorf("WriteInputF32(-1) = nil, want error")
	}
	if err := m.ReadOutputF32(-1, nil); err == nil {
		t.Errorf("ReadOutputF32(-1) = nil, want error")
	}
	if err := m.WriteInputFP16(-1, nil); err == nil {
		t.Errorf("WriteInputFP16(-1) = nil, want error")
	}
	if err := m.WriteInputFP16Channels(-1, 0, nil); err == nil {
		t.Errorf("WriteInputFP16Channels(-1) = nil, want error")
	}
	if err := m.ReadOutputFP16(-1, nil); err == nil {
		t.Errorf("ReadOutputFP16(-1) = nil, want error")
	}
	if err := m.ReadOutputFP16Channels(-1, 0, nil); err == nil {
		t.Errorf("ReadOutputFP16Channels(-1) = nil, want error")
	}
}

func TestNewMultiSurfaceEvalPlanErrors(t *testing.T) {
	var m Model
	validBinding := []SurfaceBinding{{Surface: 1, SymbolIndex: 0}}

	tests := []struct {
		name    string
		model   *Model
		inputs  []SurfaceBinding
		outputs []SurfaceBinding
		cfg     MultiSurfaceEvalPlanConfig
	}{
		{
			name:    "nil model",
			model:   nil,
			inputs:  validBinding,
			outputs: validBinding,
		},
		{
			name:    "empty inputs",
			model:   &m,
			inputs:  nil,
			outputs: validBinding,
		},
		{
			name:    "empty outputs",
			model:   &m,
			inputs:  validBinding,
			outputs: nil,
		},
		{
			name:    "signal output binding negative",
			model:   &m,
			inputs:  validBinding,
			outputs: validBinding,
			cfg: MultiSurfaceEvalPlanConfig{
				EnableMetalSignal:   true,
				SignalOutputBinding: -1,
			},
		},
		{
			name:    "signal output binding out of range",
			model:   &m,
			inputs:  validBinding,
			outputs: validBinding,
			cfg: MultiSurfaceEvalPlanConfig{
				EnableMetalSignal:   true,
				SignalOutputBinding: 1,
			},
		},
		{
			name:    "signal output binding invalid symbol index",
			model:   &m,
			inputs:  validBinding,
			outputs: []SurfaceBinding{{Surface: 1, SymbolIndex: -1}},
			cfg: MultiSurfaceEvalPlanConfig{
				EnableMetalSignal:   true,
				SignalOutputBinding: 0,
			},
		},
		{
			name:    "input nil surface",
			model:   &m,
			inputs:  []SurfaceBinding{{Surface: 0, SymbolIndex: 0}},
			outputs: validBinding,
		},
		{
			name:    "input negative symbol index",
			model:   &m,
			inputs:  []SurfaceBinding{{Surface: 1, SymbolIndex: -1}},
			outputs: validBinding,
		},
		{
			name:    "output nil surface",
			model:   &m,
			inputs:  validBinding,
			outputs: []SurfaceBinding{{Surface: 0, SymbolIndex: 0}},
		},
		{
			name:    "output negative symbol index",
			model:   &m,
			inputs:  validBinding,
			outputs: []SurfaceBinding{{Surface: 1, SymbolIndex: -1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := NewMultiSurfaceEvalPlan(tt.model, tt.inputs, tt.outputs, tt.cfg)
			if err == nil {
				plan.Close()
				t.Fatalf("NewMultiSurfaceEvalPlan(%s) = nil error, want error", tt.name)
			}
		})
	}

	var nilPlan *MultiSurfaceEvalPlan
	if err := nilPlan.Eval(); err == nil {
		t.Errorf("nilPlan.Eval() = nil, want error")
	}
	if got := nilPlan.WaitEventPort(); got != 0 {
		t.Errorf("nilPlan.WaitEventPort() = %d, want 0", got)
	}
	if got := nilPlan.SignalEventPort(); got != 0 {
		t.Errorf("nilPlan.SignalEventPort() = %d, want 0", got)
	}
	if got := nilPlan.WaitValue(); got != 0 {
		t.Errorf("nilPlan.WaitValue() = %d, want 0", got)
	}
	if got := nilPlan.SignalValue(); got != 0 {
		t.Errorf("nilPlan.SignalValue() = %d, want 0", got)
	}
	if got := nilPlan.WaitEvent(); got != nil {
		t.Errorf("nilPlan.WaitEvent() = %v, want nil", got)
	}
	if got := nilPlan.SignalEvent(); got != nil {
		t.Errorf("nilPlan.SignalEvent() = %v, want nil", got)
	}
	if err := nilPlan.Close(); err != nil {
		t.Errorf("nilPlan.Close() = %v, want nil", err)
	}
}
