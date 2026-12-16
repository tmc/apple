//go:build !darwin

package telemetry

import (
	"errors"
	"testing"

	"github.com/tmc/apple/x/ane"
)

func TestNonDarwinGracefulDegradation(t *testing.T) {
	_ = ProbeClientInfo(nil)
	_ = ProbeCacheInfo(nil)
	_ = Snapshot(nil)
	_ = ProbeDiagnostics(nil)
	_ = ModelTelemetry(nil, EvalStats{})

	if _, err := EvalWithStats(nil); !errors.Is(err, ane.ErrNoANE) {
		t.Errorf("EvalWithStats: got %v, want ErrNoANE", err)
	}
	if _, err := EvalHWTimeOnly(nil); !errors.Is(err, ane.ErrNoANE) {
		t.Errorf("EvalHWTimeOnly: got %v, want ErrNoANE", err)
	}
	if _, err := NewHWTimer(nil).Eval(); !errors.Is(err, ane.ErrNoANE) {
		t.Errorf("HWTimer.Eval: got %v, want ErrNoANE", err)
	}
	if _, err := StartDRAM(); !errors.Is(err, ane.ErrNoANE) {
		t.Errorf("StartDRAM: got %v, want ErrNoANE", err)
	}
	var meter DRAMMeter
	if _, _, err := meter.Stop(); !errors.Is(err, ane.ErrNoANE) {
		t.Errorf("DRAMMeter.Stop: got %v, want ErrNoANE", err)
	}
	if _, err := DRAMChannels(); !errors.Is(err, ane.ErrNoANE) {
		t.Errorf("DRAMChannels: got %v, want ErrNoANE", err)
	}
	if _, err := EvalWithSignalTiming(nil, 0, 0, ane.SharedEventEvalOptions{}); !errors.Is(err, ane.ErrNoANE) {
		t.Errorf("EvalWithSignalTiming: got %v, want ErrNoANE", err)
	}
	if _, err := TelemetryWithSignal(nil, 0, 0, ane.SharedEventEvalOptions{}); !errors.Is(err, ane.ErrNoANE) {
		t.Errorf("TelemetryWithSignal: got %v, want ErrNoANE", err)
	}
}
