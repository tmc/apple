//go:build darwin

package metal4_test

import (
	"fmt"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal4"
)

func ExampleProbe() {
	dev := metal.MTLCreateSystemDefaultDevice()
	caps := metal4.Probe(dev)
	fmt.Println(caps.DeviceName != "")
	// Output: true
}

func ExampleNewCommandContext() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if !metal4.Probe(dev).Ready() {
		fmt.Println("ok")
		return
	}

	ctx, err := metal4.NewCommandContext(dev, metal4.Options{
		RingDepth: 3,
		Label:     "example",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer ctx.Close()

	slot, err := ctx.Acquire(metal4.DefaultTimeout)
	if err != nil {
		fmt.Println(err)
		return
	}
	slot.Begin()
	enc := slot.CommandBuffer.ComputeCommandEncoder()
	enc.EndEncoding()
	slot.End()
	if err := ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("ok")
	// Output: ok
}
