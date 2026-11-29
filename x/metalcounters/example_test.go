//go:build darwin

package metalcounters_test

import (
	"fmt"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalcounters"
)

func ExampleProbe() {
	dev := metal.MTLCreateSystemDefaultDevice()
	caps := metalcounters.Probe(dev)
	fmt.Printf("ready=%v timestamp=%v\n", caps.Ready(), caps.TimestampCounterSet)
	// Output:
	// ready=true timestamp=true
}

func Example() {
	dev := metal.MTLCreateSystemDefaultDevice()
	s, err := metalcounters.NewSampler(dev, 4)
	if err != nil {
		panic(err)
	}
	defer s.Close()

	q := dev.NewCommandQueue()
	defer objectivec.ObjectFromID(q.GetID()).Release()

	cal := metalcounters.BeginCalibration(dev)
	cb := q.CommandBuffer()
	desc := metal.NewMTLComputePassDescriptor()
	defer desc.Release()
	if err := s.AttachComputePass(desc, 0, 1); err != nil {
		panic(err)
	}
	enc := cb.ComputeCommandEncoderWithDescriptor(desc)
	enc.EndEncoding()
	cb.Commit()
	cb.WaitUntilCompleted()
	cal.Finish(dev)

	nanos, err := s.ResolveRangeNanos(cal, 0, 2)
	if err != nil {
		panic(err)
	}
	fmt.Printf("samples=%d valid=%v\n", len(nanos), nanos[1] >= nanos[0])
	// Output:
	// samples=2 valid=true
}
