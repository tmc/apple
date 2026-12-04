//go:build darwin

package metalmem_test

import (
	"fmt"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metalmem"
)

func ExampleAllocFromSlice() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return
	}

	s, err := metalmem.AllocFromSlice(dev, []uint32{2, 3, 5})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer s.Close()

	dst := make([]uint32, s.Len())
	if err := s.CopyToHost(dst); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(dst)
	// Output: [2 3 5]
}

func ExampleSlice_Slice() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return
	}

	s, err := metalmem.AllocFromSlice(dev, []int32{10, 20, 30, 40})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer s.Close()

	sub, err := s.Slice(1, 3)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("len=%d offset=%d values=%v\n", sub.Len(), sub.Offset(), sub.HostSlice())
	// Output: len=2 offset=4 values=[20 30]
}

func ExampleArena() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return
	}

	var tracker metalmem.Tracker
	a, err := metalmem.NewTrackedArena(dev, &tracker)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer a.Close()

	weights := metalmem.UploadIn(a, []float32{1, 2, 3, 4})
	scratch := metalmem.AllocIn[float32](a, 8)
	if err := a.Err(); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("weights=%d scratch=%d bytes=%d live=%d\n",
		weights.Len(), scratch.Len(), tracker.AllocatedBytes(), tracker.LiveAllocations())
	// Output: weights=4 scratch=8 bytes=48 live=2
}
