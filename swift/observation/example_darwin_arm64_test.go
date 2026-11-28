//go:build darwin && arm64

package observation_test

import (
	"fmt"

	"github.com/tmc/apple/swift/observation"
)

func ExampleNewObservationRegistrar() {
	reg := observation.NewObservationRegistrar()
	defer reg.Close()
	equal, err := observation.ObservationRegistrarEqual(reg, reg)
	fmt.Println(equal, err)
	// Output: true <nil>
}
