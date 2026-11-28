//go:build darwin

package engineattest_test

import (
	"errors"
	"fmt"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/engineattest"
)

func Example() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		fmt.Println("did not run: true")
		return
	}
	q := engineattest.NewQueue(dev.NewCommandQueue())

	// A function that claims GPU execution without submitting a command buffer
	// through the wrapped queue fails attestation with ErrDidNotRun.
	err := q.GPU(func() error { return nil })
	fmt.Println("did not run:", errors.Is(err, engineattest.ErrDidNotRun))
	// Output:
	// did not run: true
}
