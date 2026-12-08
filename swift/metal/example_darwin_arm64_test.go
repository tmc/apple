//go:build darwin && arm64

package metal_test

import (
	"fmt"

	applemetal "github.com/tmc/apple/metal"
	"github.com/tmc/apple/swift/metal"
)

func ExampleNewMTLRasterizationRateMapDescriptorScreenSize() {
	desc, err := metal.NewMTLRasterizationRateMapDescriptorScreenSize(applemetal.MTLSize{Width: 32, Height: 24, Depth: 1})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer desc.Close()
	fmt.Println("created rasterization rate map")
	// Output: created rasterization rate map
}
