//go:build darwin

package thermal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tmc/apple/x/powersample"
)

var (
	// ErrThermalThrottled indicates the thermal state exceeded the gate's maximum.
	ErrThermalThrottled = errors.New("thermal: state exceeds benchmark gate")
	// ErrThermalRise indicates the thermal state rose during the benchmark window.
	ErrThermalRise = errors.New("thermal: state increased during benchmark")
	// ErrNotOnAC indicates the host was not on AC power when AC was required.
	ErrNotOnAC = errors.New("thermal: host is not on AC power")
)

// Gate defines thermal and power qualification criteria for benchmarks.
// The zero value requires Nominal thermal state, disallows thermal rise,
// and does not require AC power. Use DefaultGate for standard benchmark
// qualification.
type Gate struct {
	// MaxState is the highest thermal state permitted before and after a run.
	MaxState State
	// RequireAC rejects runs where either the before or after snapshot is not on AC power.
	RequireAC bool
	// AllowStateIncrease permits after.State > before.State as long as both
	// remain at or below MaxState.
	AllowStateIncrease bool
}

// DefaultGate returns the default benchmark qualification gate:
// Nominal thermal state throughout the run and AC power required.
func DefaultGate() Gate {
	return Gate{
		MaxState:  Nominal,
		RequireAC: true,
	}
}

// Check verifies that before and after snapshots satisfy the gate.
func (g Gate) Check(before, after Snapshot) error {
	var errs []error
	if before.State > g.MaxState || after.State > g.MaxState {
		errs = append(errs, fmt.Errorf("%w: before=%s after=%s max=%s",
			ErrThermalThrottled, before.State, after.State, g.MaxState))
	}
	if !g.AllowStateIncrease && after.State > before.State {
		errs = append(errs, fmt.Errorf("%w: %s -> %s",
			ErrThermalRise, before.State, after.State))
	}
	if g.RequireAC {
		if before.PowerSource.Kind != AC || after.PowerSource.Kind != AC {
			errs = append(errs, fmt.Errorf("%w: before=%s after=%s",
				ErrNotOnAC, before.PowerSource.Kind, after.PowerSource.Kind))
		}
	}
	return errors.Join(errs...)
}

// CheckBenchmarkGate evaluates before and after snapshots against DefaultGate.
func CheckBenchmarkGate(before, after Snapshot) error {
	return DefaultGate().Check(before, after)
}

// JoulesPerToken computes energy efficiency in joules per token.
// It returns 0 if tokens <= 0 or energyJ < 0.
func JoulesPerToken(energyJ float64, tokens int) float64 {
	if tokens <= 0 || energyJ < 0 {
		return 0
	}
	return energyJ / float64(tokens)
}

// Watch calls fn with a fresh Snapshot immediately and then on every interval
// until ctx is canceled, returning ctx.Err(). If interval <= 0, it defaults
// to 250ms.
func Watch(ctx context.Context, interval time.Duration, fn func(Snapshot)) error {
	if interval <= 0 {
		interval = 250 * time.Millisecond
	}
	if fn != nil {
		fn(TakeSnapshot())
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			if fn != nil {
				fn(TakeSnapshot())
			}
		}
	}
}

// RunReport summarizes a governed workload execution.
type RunReport struct {
	Before   Snapshot
	After    Snapshot
	Duration time.Duration
	GateErr  error
}

// JoulesPerToken computes joules per token from the run's combined SoC energy.
// It returns (0, false) if power measurements were unavailable or tokens <= 0.
func (r RunReport) JoulesPerToken(tokens int) (float64, bool) {
	if r.After.Power == nil || tokens <= 0 {
		return 0, false
	}
	return JoulesPerToken(r.After.Power.Energy.Combined, tokens), true
}

// Governor wraps a Gate and powersample interval to qualify and meter workloads.
type Governor struct {
	Gate           Gate
	SampleInterval time.Duration
}

// NewGovernor returns a Governor configured with gate and a 250ms power sample interval.
func NewGovernor(gate Gate) *Governor {
	return &Governor{
		Gate:           gate,
		SampleInterval: 250 * time.Millisecond,
	}
}

// CheckBenchmarkGate evaluates before and after snapshots against the governor's Gate.
func (g *Governor) CheckBenchmarkGate(before, after Snapshot) error {
	return g.Gate.Check(before, after)
}

// Watch polls thermal and power state using g.SampleInterval until ctx is canceled.
func (g *Governor) Watch(ctx context.Context, fn func(Snapshot)) error {
	return Watch(ctx, g.SampleInterval, fn)
}

// Measure runs work while capturing before/after snapshots and optional
// powersample measurements, then evaluates the governor's Gate.
// If powersample cannot start or stop, Measure degrades gracefully by recording
// the error in RunReport.After.PowerErr rather than failing the run.
func (g *Governor) Measure(ctx context.Context, work func(context.Context) error) (RunReport, error) {
	interval := g.SampleInterval
	if interval <= 0 {
		interval = 250 * time.Millisecond
	}
	before := TakeSnapshot()
	meter, startErr := powersample.Start(interval)

	start := time.Now()
	workErr := work(ctx)
	dur := time.Since(start)

	after := TakeSnapshot()
	if startErr != nil {
		after.PowerErr = startErr
	} else {
		rep, stopErr := meter.Stop()
		if stopErr != nil {
			after.PowerErr = stopErr
		} else {
			after.Power = rep
		}
	}

	rr := RunReport{
		Before:   before,
		After:    after,
		Duration: dur,
		GateErr:  g.Gate.Check(before, after),
	}
	return rr, workErr
}
