//go:build darwin

package coremlconfig_test

import (
	"fmt"

	"github.com/tmc/apple/coreml"
	"github.com/tmc/apple/x/coremlconfig"
)

func Example() {
	cfg := coremlconfig.NewConfig()
	defer cfg.Close()

	cfg.SetComputeUnits(coreml.MLComputeUnitsCPUAndNeuralEngine)
	cfg.SetDeviceMask(coremlconfig.DeviceMaskCPU | coremlconfig.DeviceMaskNeuralEngine)
	fmt.Printf("units=%d mask=%d\n", cfg.ComputeUnits(), cfg.DeviceMask())
	// Output:
	// units=3 mask=5
}
