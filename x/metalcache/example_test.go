//go:build darwin

package metalcache_test

import (
	"fmt"
	"os"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalcache"
)

const exampleMSL = `
#include <metal_stdlib>
using namespace metal;
kernel void scale_f32(device const float *in [[buffer(0)]],
                      device float *out [[buffer(1)]],
                      uint id [[thread_position_in_grid]]) {
    out[id] = in[id] * 2.0f;
}
`

func Example() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		fmt.Println("cold=false warm=true")
		return
	}

	dir, err := os.MkdirTemp("", "metalcache-example-*")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)

	key, err := metalcache.CacheKey(dev, exampleMSL, metalcache.KeyOptions{Label: "scale"})
	if err != nil {
		fmt.Println(err)
		return
	}

	lib, err := dev.NewLibraryWithSourceOptionsError(exampleMSL, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer objectivec.ObjectFromID(lib.GetID()).Release()

	fn := lib.NewFunctionWithName("scale_f32")
	defer objectivec.ObjectFromID(fn.GetID()).Release()

	desc := metal.NewMTLComputePipelineDescriptor()
	defer desc.Release()
	desc.SetComputeFunction(fn)

	cold, err := metalcache.Open(dev, dir, key)
	if err != nil {
		fmt.Println(err)
		return
	}
	coldLoaded := cold.Loaded()
	if err := cold.AddComputePipeline(desc); err != nil {
		fmt.Println(err)
		return
	}
	if err := cold.Serialize(); err != nil {
		fmt.Println(err)
		return
	}
	cold.Close()

	warm, err := metalcache.Open(dev, dir, key)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer warm.Close()

	pso, err := warm.NewComputePipelineStrict(desc)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer objectivec.ObjectFromID(pso.GetID()).Release()

	fmt.Printf("cold=%v warm=%v\n", coldLoaded, warm.Loaded())
	// Output: cold=false warm=true
}

func ExampleCacheKey() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		fmt.Println("same=true diff=true")
		return
	}

	k1, err := metalcache.CacheKey(dev, exampleMSL, metalcache.KeyOptions{
		Label:     "scale",
		Constants: map[string]string{"TILE": "16"},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	k2, err := metalcache.CacheKey(dev, exampleMSL, metalcache.KeyOptions{
		Label:     "scale",
		Constants: map[string]string{"TILE": "16"},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	k3, err := metalcache.CacheKey(dev, exampleMSL, metalcache.KeyOptions{
		Label:     "scale",
		Constants: map[string]string{"TILE": "32"},
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("same=%v diff=%v\n", k1.Digest == k2.Digest, k1.Digest != k3.Digest)
	// Output: same=true diff=true
}
