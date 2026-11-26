//go:build darwin

package thermal

import (
	"context"
	"fmt"
	"time"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/x/powersample"
)

// State represents the macOS system thermal state reported by NSProcessInfo.
type State int

const (
	// Nominal indicates the thermal state is within normal limits.
	Nominal State = State(foundation.NSProcessInfoThermalStateNominal)
	// Fair indicates the thermal state is slightly elevated.
	Fair State = State(foundation.NSProcessInfoThermalStateFair)
	// Serious indicates the thermal state is high.
	Serious State = State(foundation.NSProcessInfoThermalStateSerious)
	// Critical indicates the thermal state is significantly impacting performance.
	Critical State = State(foundation.NSProcessInfoThermalStateCritical)
)

// String returns a lowercase name for the thermal state.
func (s State) String() string {
	switch s {
	case Nominal:
		return "nominal"
	case Fair:
		return "fair"
	case Serious:
		return "serious"
	case Critical:
		return "critical"
	default:
		return fmt.Sprintf("state(%d)", int(s))
	}
}

// CurrentState returns the current system thermal state from NSProcessInfo.
func CurrentState() State {
	return State(foundation.GetProcessInfoClass().ProcessInfo().ThermalState())
}

// Snapshot records a point-in-time observation of thermal state, power source,
// and optional SoC power/energy measurements.
type Snapshot struct {
	Time        time.Time
	State       State
	PowerSource PowerSource
	// Power holds the SoC power/energy report when power sampling was
	// requested and succeeded. It is nil otherwise.
	Power *powersample.Report
	// PowerErr holds the error when power sampling was attempted and failed
	// (for example when IOReport and powermetrics privileges are unavailable).
	PowerErr error
}

// TakeSnapshot captures the current timestamp, thermal state, and power source
// without starting a power meter.
func TakeSnapshot() Snapshot {
	return Snapshot{
		Time:        time.Now(),
		State:       CurrentState(),
		PowerSource: CurrentPowerSource(),
	}
}

// SampleSnapshot captures a Snapshot and attempts to measure SoC power over
// window using x/powersample. If window <= 0, it defaults to 250ms.
// If power sampling is unavailable, SampleSnapshot does not fail: it leaves
// Power nil and records the reason in PowerErr.
func SampleSnapshot(ctx context.Context, window time.Duration) Snapshot {
	if window <= 0 {
		window = 250 * time.Millisecond
	}
	snap := TakeSnapshot()
	interval := window / 2
	if interval < 50*time.Millisecond {
		interval = 50 * time.Millisecond
	}
	m, err := powersample.Start(interval)
	if err != nil {
		snap.PowerErr = err
		return snap
	}
	timer := time.NewTimer(window)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		_, _ = m.Stop()
		snap.PowerErr = ctx.Err()
		return snap
	case <-timer.C:
	}
	rep, err := m.Stop()
	snap.Time = time.Now()
	snap.State = CurrentState()
	snap.PowerSource = CurrentPowerSource()
	if err != nil {
		snap.PowerErr = err
		return snap
	}
	snap.Power = rep
	return snap
}
