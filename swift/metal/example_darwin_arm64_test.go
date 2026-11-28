//go:build darwin && arm64

package metal_test

import (
	"fmt"

	"github.com/tmc/apple/swift/metal"
)

func ExampleNewMTLRasterizationRateMapDescriptorScreenSize() {
	desc := metal.NewMTLRasterizationRateMapDescriptorScreenSize(metal.MTLSize{Lane0: 32, Lane1: 24, Lane2: 1})
	if desc == nil {
		fmt.Println(metal.Default().Err())
		return
	}
	defer desc.Close()
	fmt.Println("created rasterization rate map")
	// Output: created rasterization rate map
}
