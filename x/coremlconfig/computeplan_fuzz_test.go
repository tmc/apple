//go:build darwin

package coremlconfig

import "testing"

// Check the placement and capability summaries independently. A CPU
// operation may also be supported by the Neural Engine.
func FuzzPlanSummary(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5})
	f.Add([]byte{128, 129})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 256 {
			return
		}
		devices := [...]ComputeDevice{DeviceCPU, DeviceGPU, DeviceNeuralEngine}
		var p Plan
		var cost, count [3]int
		var total int
		var supported bool
		for _, b := range data {
			i := b % 3
			weight := int(b >> 3)
			cost[i] += weight
			count[i]++
			total += weight
			op := OperationPlan{Device: devices[i], Cost: float64(weight) / 32, Supported: []ComputeDevice{devices[i]}}
			if b&4 != 0 && i != 2 {
				op.Supported = append(op.Supported, DeviceNeuralEngine)
			}
			supported = supported || i == 2 || b&4 != 0
			p.operations = append(p.operations, op)
		}
		if p.SupportsANE() != supported {
			t.Fatal("incorrect ANE support")
		}
		groups := [][]OperationPlan{p.CPUOperations(), p.GPUOperations(), p.ANEOperations()}
		fractions := []float64{p.CPUFraction(), p.GPUFraction(), p.ANEFraction()}
		for i, ops := range groups {
			if len(ops) != count[i] {
				t.Fatalf("%s count = %d, want %d", devices[i], len(ops), count[i])
			}
			want := float64(cost[i]) / float64(max(1, total))
			if fractions[i] != want {
				t.Fatalf("%s cost = %g, want %g", devices[i], fractions[i], want)
			}
		}
	})
}
