//go:build darwin

// Package thermal reports macOS thermal state, AC/battery power source,
// and optional SoC power readings for benchmark qualification and
// energy-per-token governing.
//
// Thermal state is read from Foundation's NSProcessInfo.thermalState,
// power source information is read from IOKit's IOPowerSources API, and
// optional SoC energy/wattage readings come from [github.com/tmc/apple/x/powersample].
// All calls use purego bindings with zero cgo.
//
// Basic usage:
//
//	snap := thermal.TakeSnapshot()
//	fmt.Printf("state=%s power=%s\n", snap.State, snap.PowerSource)
//
//	gov := thermal.NewGovernor(thermal.DefaultGate())
//	rep, err := gov.Measure(ctx, func(ctx context.Context) error {
//		return runBenchmark(ctx)
//	})
//	if err != nil {
//		log.Fatal(err)
//	}
//	if rep.GateErr != nil {
//		log.Printf("benchmark disqualified: %v", rep.GateErr)
//	}
//	if jpt, ok := rep.JoulesPerToken(tokens); ok {
//		fmt.Printf("efficiency=%.4f J/tok\n", jpt)
//	}
package thermal
