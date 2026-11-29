//go:build darwin

package screentensor_test

import (
	"fmt"
	"log"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/screentensor"
)

func Example() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		fmt.Println("no Metal device")
		return
	}

	p, err := screentensor.NewPipeline(dev, screentensor.Config{
		Width:         384,
		Height:        384,
		Mean:          screentensor.CLIPMean,
		Std:           screentensor.CLIPStd,
		DType:         screentensor.FP16,
		DiffThreshold: 0.005,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer p.Close()

	fmt.Printf("dtype=%s tensor_bytes=%d\n", p.Config().DType, p.TensorBytes())
	// Output:
	// dtype=fp16 tensor_bytes=884736
}
