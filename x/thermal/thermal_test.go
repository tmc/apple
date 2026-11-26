//go:build darwin

package thermal_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tmc/apple/x/powersample"
	"github.com/tmc/apple/x/thermal"
)

func TestStateString(t *testing.T) {
	tests := []struct {
		state thermal.State
		want  string
	}{
		{thermal.Nominal, "nominal"},
		{thermal.Fair, "fair"},
		{thermal.Serious, "serious"},
		{thermal.Critical, "critical"},
		{thermal.State(99), "state(99)"},
	}
	for _, tc := range tests {
		if got := tc.state.String(); got != tc.want {
			t.Errorf("State(%d).String() = %q, want %q", tc.state, got, tc.want)
		}
	}
}

func TestPowerSourceString(t *testing.T) {
	tests := []struct {
		ps   thermal.PowerSource
		want string
	}{
		{thermal.PowerSource{Kind: thermal.AC, BatteryPercent: -1}, "ac"},
		{thermal.PowerSource{Kind: thermal.AC, BatteryPercent: 85, Charging: true}, "ac (85%, charging)"},
		{thermal.PowerSource{Kind: thermal.Battery, BatteryPercent: 62}, "battery (62%)"},
		{thermal.PowerSource{Kind: thermal.UPS, BatteryPercent: 100}, "ups (100%)"},
		{thermal.PowerSource{Kind: thermal.Unknown, BatteryPercent: -1}, "unknown"},
	}
	for _, tc := range tests {
		if got := tc.ps.String(); got != tc.want {
			t.Errorf("%+v.String() = %q, want %q", tc.ps, got, tc.want)
		}
	}
}

func TestCheckBenchmarkGate(t *testing.T) {
	acNominal := thermal.Snapshot{
		State:       thermal.Nominal,
		PowerSource: thermal.PowerSource{Kind: thermal.AC, BatteryPercent: -1},
	}
	acFair := thermal.Snapshot{
		State:       thermal.Fair,
		PowerSource: thermal.PowerSource{Kind: thermal.AC, BatteryPercent: -1},
	}
	battNominal := thermal.Snapshot{
		State:       thermal.Nominal,
		PowerSource: thermal.PowerSource{Kind: thermal.Battery, BatteryPercent: 70},
	}

	tests := []struct {
		name    string
		gate    thermal.Gate
		before  thermal.Snapshot
		after   thermal.Snapshot
		wantErr error
	}{
		{
			name:   "default_pass",
			gate:   thermal.DefaultGate(),
			before: acNominal,
			after:  acNominal,
		},
		{
			name:    "default_rejects_battery",
			gate:    thermal.DefaultGate(),
			before:  battNominal,
			after:   battNominal,
			wantErr: thermal.ErrNotOnAC,
		},
		{
			name:    "default_rejects_thermal_rise",
			gate:    thermal.DefaultGate(),
			before:  acNominal,
			after:   acFair,
			wantErr: thermal.ErrThermalRise,
		},
		{
			name:    "default_rejects_elevated_state",
			gate:    thermal.DefaultGate(),
			before:  acFair,
			after:   acFair,
			wantErr: thermal.ErrThermalThrottled,
		},
		{
			name: "custom_allows_fair_and_rise",
			gate: thermal.Gate{
				MaxState:           thermal.Fair,
				RequireAC:          false,
				AllowStateIncrease: true,
			},
			before: battNominal,
			after:  acFair,
		},
		{
			name: "custom_still_rejects_serious",
			gate: thermal.Gate{
				MaxState:           thermal.Fair,
				AllowStateIncrease: true,
			},
			before: acNominal,
			after: thermal.Snapshot{
				State:       thermal.Serious,
				PowerSource: thermal.PowerSource{Kind: thermal.AC, BatteryPercent: -1},
			},
			wantErr: thermal.ErrThermalThrottled,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.gate.Check(tc.before, tc.after)
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("Check() = %v, want nil", err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Check() = %v, want errors.Is(_, %v)", err, tc.wantErr)
			}
		})
	}

	// Verify package-level helper matches DefaultGate.
	if err := thermal.CheckBenchmarkGate(acNominal, acNominal); err != nil {
		t.Fatalf("CheckBenchmarkGate(nominal, nominal) = %v, want nil", err)
	}
	if err := thermal.CheckBenchmarkGate(acNominal, battNominal); !errors.Is(err, thermal.ErrNotOnAC) {
		t.Fatalf("CheckBenchmarkGate(ac, battery) = %v, want ErrNotOnAC", err)
	}
}

func TestJoulesPerToken(t *testing.T) {
	tests := []struct {
		energy float64
		tokens int
		want   float64
	}{
		{10.0, 100, 0.1},
		{0.0, 50, 0.0},
		{5.0, 0, 0.0},
		{5.0, -10, 0.0},
		{-2.0, 10, 0.0},
	}
	for _, tc := range tests {
		if got := thermal.JoulesPerToken(tc.energy, tc.tokens); got != tc.want {
			t.Errorf("JoulesPerToken(%v, %d) = %v, want %v", tc.energy, tc.tokens, got, tc.want)
		}
	}

	rr := thermal.RunReport{
		After: thermal.Snapshot{
			Power: &powersample.Report{
				Energy: powersample.Power{Combined: 12.5},
			},
		},
	}
	jpt, ok := rr.JoulesPerToken(250)
	if !ok || jpt != 0.05 {
		t.Fatalf("RunReport.JoulesPerToken(250) = (%v, %v), want (0.05, true)", jpt, ok)
	}
	if _, ok := (thermal.RunReport{}).JoulesPerToken(100); ok {
		t.Fatal("RunReport with nil Power unexpectedly returned ok=true")
	}
}

func TestLiveSnapshotAndWatch(t *testing.T) {
	snap := thermal.TakeSnapshot()
	if snap.Time.IsZero() {
		t.Fatal("TakeSnapshot returned zero Time")
	}
	if snap.State < thermal.Nominal || snap.State > thermal.Critical {
		t.Fatalf("unexpected CurrentState: %v", snap.State)
	}
	if snap.PowerSource.BatteryPercent < -1 || snap.PowerSource.BatteryPercent > 100 {
		t.Fatalf("unexpected BatteryPercent: %d", snap.PowerSource.BatteryPercent)
	}
	t.Logf("live snapshot: state=%s power=%s", snap.State, snap.PowerSource)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Millisecond)
	defer cancel()
	var count int
	err := thermal.Watch(ctx, 30*time.Millisecond, func(s thermal.Snapshot) {
		count++
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Watch() = %v, want context.DeadlineExceeded", err)
	}
	if count < 2 {
		t.Fatalf("Watch invoked callback %d times, want >= 2", count)
	}
}

func TestGovernorMeasure(t *testing.T) {
	gov := thermal.NewGovernor(thermal.Gate{
		MaxState:           thermal.Critical,
		RequireAC:          false,
		AllowStateIncrease: true,
	})
	gov.SampleInterval = 50 * time.Millisecond

	rr, err := gov.Measure(context.Background(), func(ctx context.Context) error {
		time.Sleep(120 * time.Millisecond)
		return nil
	})
	if err != nil {
		t.Fatalf("Measure() error = %v", err)
	}
	if rr.GateErr != nil {
		t.Fatalf("Measure() GateErr = %v, want nil for permissive gate", rr.GateErr)
	}
	if rr.Duration < 100*time.Millisecond {
		t.Fatalf("Measure() Duration = %v, want >= 100ms", rr.Duration)
	}
	if rr.After.Power != nil {
		t.Logf("measured power: %.3f J (%.2f W avg, %d samples)",
			rr.After.Power.Energy.Combined, rr.After.Power.Average.Combined, rr.After.Power.Samples)
	} else {
		t.Logf("power sampling unavailable (graceful degrade): %v", rr.After.PowerErr)
	}
}
