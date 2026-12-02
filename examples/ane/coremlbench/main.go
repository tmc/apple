//go:build darwin && arm64

// Command coremlbench compares warmed Core ML prediction and direct ANE evaluation.
package main

import (
	"flag"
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
	runs  = 20
	calls = 100
)

func main() {
	log.SetFlags(0)
	channels := flag.Int("channels", 128, "fixture channels")
	spatial := flag.Int("spatial", 512, "fixture positions")
	fp16 := flag.Bool("fp16", false, "fixture uses FP16 inputs and outputs")
	planOnly := flag.Bool("plan-only", false, "check placement without prediction")
	flag.Parse()
	if flag.NArg() != 1 || *channels <= 0 || *spatial <= 0 || os.Getenv("GPU_LOCK_HELD") == "" {
		log.Fatal("usage (under gpu-lock and memguard): coremlbench [flags] model.mlmodelc")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := foundation.NewNSAutoreleasePool()
	defer pool.Drain()
	path := flag.Arg(0)
	if err := requireANEPlan(path); err != nil {
		log.Fatal(err)
	}
	if !*planOnly {
		if err := run(path, *channels, *spatial, *fp16); err != nil {
			log.Fatal(err)
		}
	}
}

func run(path string, channels, spatial int, fp16 bool) error {
	elements := channels * spatial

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
	shape := []foundation.NSNumber{foundation.NewNSNumberWithInt(1), foundation.NewNSNumberWithInteger(channels),
		foundation.NewNSNumberWithInt(1), foundation.NewNSNumberWithInteger(spatial)}
	dtype := coreml.MLMultiArrayDataTypeFloat32
	if fp16 {
		dtype = coreml.MLMultiArrayDataTypeFloat16
	}
	input, err := coreml.NewMLMultiArrayWithShapeDataTypeError(shape, dtype)
	if err != nil {
		return err
	}
	dict := foundation.NewNSDictionaryWithObjectForKey(coreml.NewMLFeatureValueWithMultiArray(input),
		foundation.NewNSStringWithString("x"))
	provider, err := coreml.NewMLDictionaryFeatureProviderWithDictionaryError(dict)
	if err != nil {
		return err
	}

	backing, err := coreml.NewMLMultiArrayWithShapeDataTypeError(shape, dtype)
	if err != nil {
		return err
	}
	options := coreml.NewMLPredictionOptions()
	defer options.Release()
	outputs := foundation.NewNSDictionaryWithObjectForKey(backing, foundation.NewNSStringWithString("y"))
	options.SetOutputBackings(outputs)
	backingPointer := backing.DataPointer()

	coreInput := make([]float32, elements)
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
		if fp16 {
			words := unsafe.Slice((*uint16)(input.DataPointer()), elements)
			for i, x := range coreInput {
				words[i] = ane.Float32ToFP16(x)
			}
			if err := direct.WriteInputFP16(0, coreInput); err != nil {
				return err
			}
		} else {
			copy(unsafe.Slice((*float32)(input.DataPointer()), elements), coreInput)
			if err := direct.WriteInputF32(0, coreInput); err != nil {
				return err
			}
		}
		if err := direct.Eval(); err != nil {
			return err
		}
		read := direct.ReadOutputF32
		if fp16 {
			read = direct.ReadOutputFP16
		}
		if err := read(0, directOutput); err != nil {
			return err
		}
		output, err := model.PredictionFromFeaturesError(provider)
		if err != nil {
			return err
		}
		array := output.FeatureValueForName("y").MultiArrayValue()
		if array.Count() != elements || array.DataType() != dtype {
			return fmt.Errorf("unexpected Core ML output count %d or dtype %v", array.Count(), array.DataType())
		}
		coreOutput := make([]float32, elements)
		if fp16 {
			for i, x := range unsafe.Slice((*uint16)(array.DataPointer()), elements) {
				coreOutput[i] = ane.FP16ToFloat32(x)
			}
		} else {
			copy(coreOutput, unsafe.Slice((*float32)(array.DataPointer()), elements))
		}
		backed, err := model.PredictionFromFeaturesOptionsError(provider, options)
		if err != nil {
			return fmt.Errorf("Core ML output backings: %w", err)
		}
		backedArray := backed.FeatureValueForName("y").MultiArrayValue()
		if backedArray.Count() != elements || backedArray.DataType() != dtype ||
			backingPointer == nil || backing.DataPointer() != backingPointer || backedArray.DataPointer() != backingPointer {
			return fmt.Errorf("Core ML did not return the preallocated output buffer")
		}
		if fp16 {
			for i, x := range unsafe.Slice((*uint16)(backingPointer), elements) {
				if got := ane.FP16ToFloat32(x); got != coreOutput[i] {
					return fmt.Errorf("backed parity mismatch at %d: got %g, want %g", i, got, coreOutput[i])
				}
			}
		} else if !slices.Equal(unsafe.Slice((*float32)(backingPointer), elements), coreOutput) {
			return fmt.Errorf("backed parity mismatch")
		}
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
	fmt.Println("Core ML returned the same preallocated output data pointer for both inputs")

	predict := func() error {
		_, err := model.PredictionFromFeaturesError(provider)
		return err
	}
	predictBacked := func() error {
		_, err := model.PredictionFromFeaturesOptionsError(provider, options)
		return err
	}
	for _, experiment := range []struct {
		name string
		fn   [2]func() error
	}{
		{"CoreML/CoreML (A/A)", [2]func() error{predict, predict}},
		{"CoreML/default-vs-backed (A/B)", [2]func() error{predict, predictBacked}},
		{"CoreML-backed/direct-ANE (A/B)", [2]func() error{predictBacked, direct.Eval}},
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

	return nil
}

func requireANEPlan(path string) error {
	plan, err := coremlconfig.LoadPlan(path, coremlconfig.PlanOptions{ComputeUnits: coremlconfig.ComputeUnitsCPUAndNeuralEngine})
	if err != nil {
		return fmt.Errorf("refusing to time: Core ML compute plan: %w", err)
	}
	if !plan.Analyzable() {
		return fmt.Errorf("refusing to time: Core ML compute plan: %s", plan.Unreadable())
	}
	compute := 0
	var rejected []string
	for _, op := range plan.Operations() {
		if op.Name == "const" {
			continue
		}
		compute++
		fmt.Printf("Core ML plan: %s preferred=%s supported=%v\n", op.Name, op.Device, op.Supported)
		if op.Device != coremlconfig.DeviceNeuralEngine {
			rejected = append(rejected, fmt.Sprintf("%s prefers %s", op.Name, op.Device))
		}
	}
	if compute == 0 || len(rejected) != 0 {
		return fmt.Errorf("refusing to time: expected ANE preference for every compute operation (%d operations, %v)", compute, rejected)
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
