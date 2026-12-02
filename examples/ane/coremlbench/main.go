//go:build darwin && arm64

// Command coremlbench compares warmed Core ML prediction and direct ANE evaluation.
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"time"
	"unsafe"

	"github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/telemetry"
	"github.com/tmc/apple/x/coremlconfig"
)

const (
	channels = 128
	spatial  = 512
	elements = channels * spatial
	runs     = 20
	calls    = 100
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 || os.Getenv("GPU_LOCK_HELD") == "" {
		log.Fatal("usage (under gpu-lock and memguard): coremlbench model.mlmodelc")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := run(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func run(path string) error {
	pool := foundation.NewNSAutoreleasePool()
	defer pool.Drain()

	// Use the same compiled MIL and weight blob on both paths.
	mil, err := os.ReadFile(filepath.Join(path, "model.mil"))
	if err != nil {
		return err
	}
	weights, err := os.ReadFile(filepath.Join(path, "weights", "weight.bin"))
	if err != nil {
		return err
	}
	client, err := ane.Open()
	if err != nil {
		return err
	}
	defer client.Close()
	direct, err := client.Compile(ane.CompileOptions{ModelType: ane.ModelTypeMIL, MILText: mil, WeightFiles: []ane.WeightFile{{Path: "@model_path/weights/weight.bin", Blob: weights}}})
	if err != nil {
		return err
	}
	defer direct.Close()

	config := coreml.NewMLModelConfiguration()
	config.SetComputeUnits(coreml.MLComputeUnitsCPUAndNeuralEngine)
	model, err := coreml.NewMLModelWithContentsOfURLConfigurationError(foundation.NewNSURLFileURLWithPath(path), config)
	if err != nil {
		return err
	}
	shape := []foundation.NSNumber{foundation.NewNSNumberWithInt(1), foundation.NewNSNumberWithInt(channels),
		foundation.NewNSNumberWithInt(1), foundation.NewNSNumberWithInt(spatial)}
	input, err := coreml.NewMLMultiArrayWithShapeDataTypeError(shape, coreml.MLMultiArrayDataTypeFloat32)
	if err != nil {
		return err
	}
	dict := foundation.NewNSDictionaryWithObjectForKey(coreml.NewMLFeatureValueWithMultiArray(input),
		foundation.NewNSStringWithString("x"))
	provider, err := coreml.NewMLDictionaryFeatureProviderWithDictionaryError(dict)
	if err != nil {
		return err
	}

	coreInput := unsafe.Slice((*float32)(input.DataPointer()), elements)
	directOutput := make([]float32, elements)
	request := direct.RawRequest()
	inputSurface, outputSurface := direct.InputSurface(0), direct.OutputSurface(0)
	if request == 0 || inputSurface == 0 || outputSurface == 0 {
		return fmt.Errorf("missing direct ANE request or surface")
	}
	for _, offset := range []int{0, 3} {
		for i := range coreInput {
			coreInput[i] = float32((i*13+i/spatial+offset)%7 - 3)
		}
		if err := direct.WriteInputF32(0, coreInput); err != nil {
			return err
		}
		if err := direct.Eval(); err != nil {
			return err
		}
		if err := direct.ReadOutputF32(0, directOutput); err != nil {
			return err
		}
		output, err := model.PredictionFromFeaturesError(provider)
		if err != nil {
			return err
		}
		array := output.FeatureValueForName("y").MultiArrayValue()
		if array.Count() != elements || array.DataType() != coreml.MLMultiArrayDataTypeFloat32 {
			return fmt.Errorf("unexpected Core ML output count %d or dtype %v", array.Count(), array.DataType())
		}
		coreOutput := unsafe.Slice((*float32)(array.DataPointer()), elements)
		for i := range coreInput {
			c, x := i/spatial, i%spatial
			var sum float32
			for k := range channels {
				weight := float32((c*3+k*7+c*k)%5-2) / 64
				sum += coreInput[k*spatial+x] * weight
			}
			want := max(sum, 0)
			if directOutput[i] != want || coreOutput[i] != want {
				return fmt.Errorf("parity mismatch at %d: direct %g, Core ML %g, want %g", i, directOutput[i], coreOutput[i], want)
			}
		}
	}
	if direct.RawRequest() != request || direct.InputSurface(0) != inputSurface || direct.OutputSurface(0) != outputSurface {
		return fmt.Errorf("direct ANE request or surface changed between inputs")
	}
	fmt.Printf("parity: both paths matched all %d values on two distinct inputs\n", elements)
	fmt.Println("direct ANE reused the request and both IOSurfaces")

	predict := func() error {
		_, err := model.PredictionFromFeaturesError(provider)
		return err
	}
	for _, experiment := range []struct {
		name string
		fn   [2]func() error
	}{
		{"CoreML/CoreML (A/A)", [2]func() error{predict, predict}},
		{"CoreML/direct-ANE (A/B)", [2]func() error{predict, direct.Eval}},
	} {
		for _, f := range experiment.fn {
			if _, err := sample(f); err != nil {
				return err
			}
		}
		var data [2][]float64
		fmt.Printf("%s, %d runs per arm, %d calls per run\n", experiment.name, runs, calls)
		for i := range runs {
			for _, arm := range []int{i % 2, 1 - i%2} {
				d, err := sample(experiment.fn[arm])
				if err != nil {
					return fmt.Errorf("%s run %d arm %d: %w", experiment.name, i+1, arm, err)
				}
				us := float64(d) / calls / float64(time.Microsecond)
				data[arm] = append(data[arm], us)
			}
		}
		// Report after the experiment to keep stdout I/O out of the interleave.
		for i := range runs {
			for _, arm := range []int{i % 2, 1 - i%2} {
				fmt.Printf("run %02d arm %d: %.3f us/call\n", i+1, arm, data[arm][i])
			}
		}
		for _, values := range data {
			slices.Sort(values)
		}
		a := (data[0][runs/2-1] + data[0][runs/2]) / 2
		b := (data[1][runs/2-1] + data[1][runs/2]) / 2
		fmt.Printf("median A %.3f us/call, median B %.3f us/call, B vs A latency %+.2f%%\n", a, b, (b/a-1)*100)
	}

	// Collect placement and instrumentation separately from the timed calls.
	stats, err := telemetry.EvalWithStats(direct)
	if err != nil {
		fmt.Printf("direct ANE perf stats unavailable: %v\n", err)
	} else {
		fmt.Printf("direct ANE perf stats: hardware time %d ns (zero means unavailable), entries %d, counters %d, raw bytes %d\n",
			stats.HWExecutionNS, stats.PerfStatsEntries, len(stats.PerfCounters), len(stats.RawStatsData))
	}

	plan, err := coremlconfig.LoadPlan(path, coremlconfig.PlanOptions{ComputeUnits: coremlconfig.ComputeUnitsCPUAndNeuralEngine})
	if err != nil {
		fmt.Printf("Core ML compute plan unavailable: %v\n", err)
	} else if !plan.Analyzable() {
		fmt.Printf("Core ML compute plan unavailable: %s\n", plan.Unreadable())
	} else {
		for _, op := range plan.Operations() {
			fmt.Printf("Core ML plan: %s preferred=%s supported=%v\n", op.Name, op.Device, op.Supported)
		}
	}
	return nil
}

func sample(f func() error) (time.Duration, error) {
	pool := foundation.NewNSAutoreleasePool()
	defer pool.Drain()
	start := time.Now()
	for range calls {
		if err := f(); err != nil {
			return 0, err
		}
	}
	return time.Since(start), nil
}
