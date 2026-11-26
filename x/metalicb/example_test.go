//go:build darwin

package metalicb_test

import (
	"fmt"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metalicb"
)

func Example() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if !metalicb.SupportsComputeICB(dev) {
		fmt.Println("unsupported")
		return
	}

	g, err := metalicb.NewGraph(dev, metalicb.Config{
		MaxCommands:      8,
		MaxKernelBuffers: 4,
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer g.Close()

	fmt.Println("size:", g.Size())
	// Output:
	// size: 8
}
