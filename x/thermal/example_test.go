//go:build darwin

package thermal_test

import (
	"fmt"

	"github.com/tmc/apple/x/thermal"
)

func Example() {
	before := thermal.Snapshot{
		State:       thermal.Nominal,
		PowerSource: thermal.PowerSource{Kind: thermal.AC, BatteryPercent: -1},
	}
	after := before
	if err := thermal.CheckBenchmarkGate(before, after); err != nil {
		fmt.Println("disqualified:", err)
		return
	}
	fmt.Printf("qualified: %.3f J/tok\n", thermal.JoulesPerToken(4.5, 150))
	// Output:
	// qualified: 0.030 J/tok
}

func ExampleJoulesPerToken() {
	fmt.Printf("%.4f J/tok\n", thermal.JoulesPerToken(12.5, 500))
	// Output:
	// 0.0250 J/tok
}
