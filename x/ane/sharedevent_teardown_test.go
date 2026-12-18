//go:build darwin

package ane

import (
	"context"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/tmc/apple/x/coremlcompiler"
	"github.com/tmc/apple/x/coremlcompiler/nnproto"
)

func compileScalePackageModelForTeardown(t *testing.T, client *Client, channels, spatial int) *Model {
	t.Helper()
	weights := make([]float32, channels*channels)
	for c := 0; c < channels; c++ {
		weights[c*channels+c] = 2.0
	}
	conv, err := nnproto.Conv1x1("scale2", "x", "out", channels, channels, weights)
	if err != nil {
		t.Fatalf("nnproto.Conv1x1: %v", err)
	}
	m := nnproto.Model{
		Inputs:  []nnproto.Feature{{Name: "x", Shape: []int64{int64(channels), 1, int64(spatial)}}},
		Outputs: []nnproto.Feature{{Name: "out", Shape: []int64{int64(channels), 1, int64(spatial)}}},
		Layers:  []nnproto.Layer{conv},
	}
	protoBytes, err := m.Encode()
	if err != nil {
		t.Fatalf("nnproto encode: %v", err)
	}
	mlmodelPath := filepath.Join(t.TempDir(), "scale2.mlmodel")
	if err := os.WriteFile(mlmodelPath, protoBytes, 0o644); err != nil {
		t.Fatalf("write mlmodel: %v", err)
	}
	modelcPath, err := coremlcompiler.CompileMLModelAtURL(mlmodelPath)
	if err != nil {
		t.Fatalf("CompileMLModelAtURL: %v", err)
	}
	compiled, err := client.Compile(CompileOptions{
		ModelType:   ModelTypePackage,
		PackagePath: modelcPath,
	})
	if err != nil {
		t.Fatalf("client.Compile(ModelTypePackage): %v", err)
	}
	return compiled
}

func writePackageInput(t *testing.T, m *Model, in []float32) {
	t.Helper()
	if m.InputLayout(0).ElemSize == 2 {
		if err := m.WriteInputFP16(0, in); err != nil {
			t.Fatalf("WriteInputFP16: %v", err)
		}
		return
	}
	if err := m.WriteInputF32(0, in); err != nil {
		t.Fatalf("WriteInputF32: %v", err)
	}
}

func readPackageOutput(t *testing.T, m *Model, n int) []float32 {
	t.Helper()
	out := make([]float32, n)
	if m.OutputLayout(0).ElemSize == 2 {
		if err := m.ReadOutputFP16(0, out); err != nil {
			t.Fatalf("ReadOutputFP16: %v", err)
		}
		return out
	}
	if err := m.ReadOutputF32(0, out); err != nil {
		t.Fatalf("ReadOutputF32: %v", err)
	}
	return out
}

// TestPackageModelSharedEventTeardownSubprocess exercises package-model
// shared-event evaluation and full Close (unmap, unload, and ObjC release) in
// isolated subprocesses so any AppleNeuralEngine SIGSEGV/SIGABRT fails the
// subtest cleanly rather than crashing the parent test binary.
func TestPackageModelSharedEventTeardownSubprocess(t *testing.T) {
	if mode := os.Getenv("ANE_SHARED_EVENT_TEARDOWN_MODE"); mode != "" {
		runSharedEventTeardownChild(t, mode)
		return
	}

	cases := []struct {
		name string
		env  []string
	}{
		{name: "signal_close"},
		{name: "signal_direct_close", env: []string{"ANE_SHARED_USE_DIRECT=1"}},
		{name: "bidirectional_close"},
		{name: "repeated_compile_eval_close"},
		{name: "evalplan_signal_close"},
		{name: "evalplan_model_close_first"},
		{name: "concurrent_eval_and_close"},
		{name: "abandoned_timeout_safe_close"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()

			cmd := exec.CommandContext(ctx, os.Args[0],
				"-test.v",
				"-test.timeout=30s",
				"-test.run=^TestPackageModelSharedEventTeardownSubprocess$",
			)
			cmd.Env = append(os.Environ(),
				"ANE_TEST_SUBPROCESS=1",
				"ANE_SHARED_EVENT_TEARDOWN_MODE="+tc.name,
			)
			cmd.Env = append(cmd.Env, tc.env...)

			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("subprocess %s failed: %v\n%s", tc.name, err, string(out))
			}
		})
	}
}

func runSharedEventTeardownChild(t *testing.T, mode string) {
	c, err := Open()
	if errors.Is(err, ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatalf("ane.Open: %v", err)
	}
	defer c.Close()

	const (
		channels = 4
		spatial  = 16
	)
	cfg := SharedEventEvalOptions{
		DisableIOFencesUseSharedEvents: true,
	}

	switch mode {
	case "signal_close", "signal_direct_close":
		m := compileScalePackageModelForTeardown(t, c, channels, spatial)
		ev, err := NewSharedEvent()
		if err != nil {
			m.Close()
			t.Fatalf("NewSharedEvent: %v", err)
		}
		defer ev.Close()

		in := make([]float32, channels*spatial)
		for i := range in {
			in[i] = float32((i % 16) + 1)
		}
		writePackageInput(t, m, in)
		if err := m.EvalWithSignal(ev, 1, cfg); err != nil {
			m.Close()
			t.Fatalf("EvalWithSignal: %v", err)
		}
		if !ev.Wait(1, 2*time.Second) {
			m.Close()
			t.Fatalf("timed out waiting for signal 1 (got %d)", ev.SignaledValue())
		}
		out := readPackageOutput(t, m, len(in))
		for i, got := range out {
			want := 2 * in[i]
			if math.Abs(float64(got-want)) > 0.1 {
				m.Close()
				t.Fatalf("out[%d] = %v, want %v", i, got, want)
			}
		}
		if err := m.Close(); err != nil {
			t.Fatalf("Close after EvalWithSignal: %v", err)
		}
		if m.mapped || m.objsRetained || !m.closed {
			t.Fatalf("post-Close state mapped=%v objsRetained=%v closed=%v", m.mapped, m.objsRetained, m.closed)
		}
		// Second Close must be a safe no-op.
		if err := m.Close(); err != nil {
			t.Fatalf("second Close: %v", err)
		}

	case "bidirectional_close":
		m := compileScalePackageModelForTeardown(t, c, channels, spatial)
		ev, err := NewSharedEvent()
		if err != nil {
			m.Close()
			t.Fatalf("NewSharedEvent: %v", err)
		}
		defer ev.Close()

		in := make([]float32, channels*spatial)
		var val uint64
		for iter := range 5 {
			for i := range in {
				in[i] = float32((i%16)+1) + float32(iter)
			}
			writePackageInput(t, m, in)
			waitVal := val + 1
			sigVal := val + 2
			val = sigVal

			ev.Signal(waitVal)
			if err := m.EvalBidirectionalEvents(ev, waitVal, ev, sigVal, cfg); err != nil {
				m.Close()
				t.Fatalf("iter %d EvalBidirectionalEvents: %v", iter, err)
			}
			if !ev.Wait(sigVal, 2*time.Second) {
				m.Close()
				t.Fatalf("iter %d wait timeout for %d (got %d)", iter, sigVal, ev.SignaledValue())
			}
		}
		// Interleave a regular Eval before Close.
		if err := m.Eval(); err != nil {
			m.Close()
			t.Fatalf("Eval after shared-event evals: %v", err)
		}
		if err := m.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

	case "repeated_compile_eval_close":
		// Exceed the ~15 live ANE program instance limit to verify that Close
		// actually unloads and releases package models after shared-event evals.
		ev, err := NewSharedEvent()
		if err != nil {
			t.Fatalf("NewSharedEvent: %v", err)
		}
		defer ev.Close()

		in := make([]float32, channels*spatial)
		for i := range in {
			in[i] = float32((i % 8) + 1)
		}
		for cycle := range 20 {
			m := compileScalePackageModelForTeardown(t, c, channels, spatial)
			writePackageInput(t, m, in)
			sigVal := uint64(cycle + 1)
			if err := m.EvalWithSignal(ev, sigVal, cfg); err != nil {
				m.Close()
				t.Fatalf("cycle %d EvalWithSignal: %v", cycle, err)
			}
			if !ev.Wait(sigVal, 2*time.Second) {
				m.Close()
				t.Fatalf("cycle %d wait timeout for %d (got %d)", cycle, sigVal, ev.SignaledValue())
			}
			if err := m.Close(); err != nil {
				t.Fatalf("cycle %d Close: %v", cycle, err)
			}
		}

	case "evalplan_signal_close":
		m := compileScalePackageModelForTeardown(t, c, channels, spatial)
		planCfg := DefaultMultiSurfaceEvalPlanConfig()
		planCfg.EnableMetalSignal = true
		planCfg.SignalValue = 1
		plan, err := NewMultiSurfaceEvalPlan(m, m.inputBindings(), m.outputBindings(), planCfg)
		if err != nil {
			m.Close()
			t.Fatalf("NewMultiSurfaceEvalPlan: %v", err)
		}
		if err := plan.Eval(); err != nil {
			plan.Close()
			m.Close()
			t.Fatalf("plan.Eval: %v", err)
		}
		if err := plan.Close(); err != nil {
			m.Close()
			t.Fatalf("plan.Close: %v", err)
		}
		if err := m.Close(); err != nil {
			t.Fatalf("m.Close: %v", err)
		}

	case "evalplan_model_close_first":
		m := compileScalePackageModelForTeardown(t, c, channels, spatial)
		planCfg := DefaultMultiSurfaceEvalPlanConfig()
		planCfg.EnableMetalSignal = true
		planCfg.SignalValue = 1
		plan, err := NewMultiSurfaceEvalPlan(m, m.inputBindings(), m.outputBindings(), planCfg)
		if err != nil {
			m.Close()
			t.Fatalf("NewMultiSurfaceEvalPlan: %v", err)
		}
		if err := plan.Eval(); err != nil {
			plan.Close()
			m.Close()
			t.Fatalf("plan.Eval: %v", err)
		}
		// Close model before plan; model.Close must drain and close active plans first.
		if err := m.Close(); err != nil {
			t.Fatalf("m.Close before plan.Close: %v", err)
		}
		if err := plan.Close(); err != nil {
			t.Fatalf("plan.Close after m.Close: %v", err)
		}

	case "concurrent_eval_and_close":
		for round := range 4 {
			m := compileScalePackageModelForTeardown(t, c, channels, spatial)
			ev, err := NewSharedEvent()
			if err != nil {
				m.Close()
				t.Fatalf("round %d NewSharedEvent: %v", round, err)
			}

			var wg sync.WaitGroup
			start := make(chan struct{})
			for g := range 2 {
				wg.Add(1)
				go func(id int) {
					defer wg.Done()
					<-start
					for iter := range 3 {
						_ = m.EvalWithSignal(ev, uint64(id*10+iter+1), cfg)
					}
				}(g)
			}
			var closeErr error
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				time.Sleep(time.Duration(round) * time.Millisecond)
				closeErr = m.Close()
			}()
			close(start)
			wg.Wait()
			if closeErr != nil {
				ev.Close()
				t.Fatalf("round %d Close: %v", round, closeErr)
			}
			// Subsequent eval on closed model must fail cleanly.
			if err := m.EvalWithSignal(ev, 99, cfg); err == nil {
				ev.Close()
				t.Fatalf("round %d EvalWithSignal after Close succeeded, want error", round)
			}
			ev.Close()
		}

	case "abandoned_timeout_safe_close":
		origTimeout := sharedEventCompletionTimeout
		sharedEventCompletionTimeout = 150 * time.Millisecond
		defer func() { sharedEventCompletionTimeout = origTimeout }()

		m := compileScalePackageModelForTeardown(t, c, channels, spatial)
		ev, err := NewSharedEvent()
		if err != nil {
			m.Close()
			t.Fatalf("NewSharedEvent: %v", err)
		}
		defer ev.Close()

		// Wait on value 42 without ever signaling it first so completion times out.
		err = m.EvalWithWait(ev, 42, cfg)
		if err == nil {
			m.Close()
			t.Fatal("EvalWithWait on unsignaled event succeeded, want timeout error")
		}
		if err := m.Close(); err == nil {
			t.Fatal("Close after abandoned shared-event timeout = nil, want error")
		}
		// Signal after Close so any late completion callback runs safely.
		ev.Signal(42)
		time.Sleep(50 * time.Millisecond)

	default:
		t.Fatalf("unknown teardown mode %q", mode)
	}
}
