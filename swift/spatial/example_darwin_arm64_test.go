//go:build darwin && arm64

package spatial_test

import (
	"fmt"

	"github.com/tmc/apple/swift/spatial"
)

func ExampleDimension3DSetX() {
	axis := spatial.Dimension3DSetX()
	defer axis.Close()
	fmt.Println(axis.RawValue())
	// Output: 1
}
