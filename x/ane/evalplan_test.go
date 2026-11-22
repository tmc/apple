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
