//go:build darwin

package metal_test

import (
	"fmt"

	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metal"
)

func ExampleDevice_AllocBuffer() {
	dev, err := metal.NewDevice()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer dev.Close()

	buf, err := dev.AllocBuffer(16)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer objectivec.ObjectFromID(buf.GetID()).Release()

	fmt.Println(buf.Length())
	// Output: 16
}

func ExampleThreads() {
	size := metal.Threads(256)
	fmt.Println(size.Width, size.Height, size.Depth)
	// Output: 256 1 1
}

func ExampleThreadgroups() {
	groups := metal.Threadgroups(1000, 64)
	fmt.Println(groups.Width, groups.Height, groups.Depth)
	// Output: 16 1 1
}

func ExampleCommandBufferFailure_String() {
	fmt.Println(metal.CommandBufferDeviceTimeout)
	// Output: device timeout
}
