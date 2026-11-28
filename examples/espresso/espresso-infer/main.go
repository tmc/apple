//go:build darwin

// Command espresso-infer runs a minimal Espresso neural network using
// github.com/tmc/apple/x/espresso.
//
// By default it writes a self-contained single-layer ReLU network to a
// temporary directory, runs inference on the selected backend, prints the
// blob dimensions and input/output vectors, and removes the temporary files
// on exit. Pass -net to load an existing .espresso.net file instead.
//
// Usage:
//
//	espresso-infer [-platform cpu|gpu|ane|auto] [-mode plan|eval] [-net path]
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tmc/apple/x/espresso"
)

const minimalReluNetJSON = `{
  "storage": "model.espresso.weights",
  "format_version": 200,
  "layers": [
    {
      "name": "relu0",
      "type": "activation",
      "mode": 0,
      "bottom": "x",
      "top": "y",
      "weights": {}
    }
  ]
}
`

const minimalReluShapeJSON = `{
  "layer_shapes": {
    "x": {
      "k": 1,
      "w": 4,
      "n": 1,
      "h": 1,
      "_rank": 4
    },
    "y": {
      "k": 1,
      "w": 4,
      "n": 1,
      "h": 1,
      "_rank": 4
    }
  }
}
`

var defaultInput = []float32{-2.5, -0.25, 0.0, 3.75}

func main() {
	platformFlag := flag.String("platform", "cpu", "execution backend: cpu, gpu, ane, or auto")
	modeFlag := flag.String("mode", "plan", "execution API: plan or eval")
	netFlag := flag.String("net", "", "path to an .espresso.net file (default: built-in ReLU network)")
	flag.Parse()

	if err := run(*platformFlag, *modeFlag, *netFlag); err != nil {
		fmt.Fprintf(os.Stderr, "espresso-infer: %v\n", err)
		os.Exit(1)
	}
}

func run(platformName, mode, netPath string) error {
	plat, err := parsePlatform(platformName)
	if err != nil {
		return err
	}

	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "plan" && mode != "eval" {
		return fmt.Errorf("unknown mode %q (want plan or eval)", mode)
	}

	if netPath == "" {
		var cleanup func()
		netPath, cleanup, err = writeMinimalReluNet()
		if err != nil {
			return err
		}
		defer cleanup()
	}

	switch mode {
	case "plan":
		return runPlan(plat, netPath)
	case "eval":
		return runEval(plat, netPath)
	default:
		return fmt.Errorf("unknown mode %q", mode)
	}
}

func parsePlatform(name string) (espresso.Platform, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "cpu":
		return espresso.PlatformCPU, nil
	case "gpu":
		return espresso.PlatformGPU, nil
	case "ane":
		return espresso.PlatformANE, nil
	case "auto":
		return espresso.PlatformAuto, nil
	default:
		return 0, fmt.Errorf("unknown platform %q (want cpu, gpu, ane, or auto)", name)
	}
}

func writeMinimalReluNet() (string, func(), error) {
	dir, err := os.MkdirTemp("", "espresso-infer-*")
	if err != nil {
		return "", nil, fmt.Errorf("create temp dir: %w", err)
	}
	cleanup := func() { _ = os.RemoveAll(dir) }

	netPath := filepath.Join(dir, "model.espresso.net")
	shapePath := filepath.Join(dir, "model.espresso.shape")
	weightsPath := filepath.Join(dir, "model.espresso.weights")

	if err := os.WriteFile(netPath, []byte(minimalReluNetJSON), 0o600); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("write network: %w", err)
	}
	if err := os.WriteFile(shapePath, []byte(minimalReluShapeJSON), 0o600); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("write shape: %w", err)
	}
	// Non-empty weights file: Espresso mmaps the storage file, and mmap rejects 0-byte files.
	if err := os.WriteFile(weightsPath, make([]byte, 16), 0o600); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("write weights: %w", err)
	}
	return netPath, cleanup, nil
}

func runPlan(plat espresso.Platform, netPath string) error {
	plan, err := espresso.OpenPlan(espresso.WithPlatform(plat))
	if err != nil {
		return fmt.Errorf("open plan: %w", err)
	}
	defer plan.Close()

	net, err := plan.AddNetwork(netPath, espresso.StorageFP32)
	if err != nil {
		return fmt.Errorf("add network: %w", err)
	}
	if err := plan.Build(); err != nil {
		return fmt.Errorf("build plan: %w", err)
	}

	inDims, err := net.QueryBlobDimensions("x")
	if err != nil {
		return fmt.Errorf("query input dims: %w", err)
	}
	outDims, err := net.QueryBlobDimensions("y")
	if err != nil {
		return fmt.Errorf("query output dims: %w", err)
	}

	inBuf, err := net.BindInputBuffer("x")
	if err != nil {
		return fmt.Errorf("bind input: %w", err)
	}
	outBuf, err := net.BindOutputBuffer("y")
	if err != nil {
		return fmt.Errorf("bind output: %w", err)
	}

	inSlice := inBuf.Float32()
	if len(inSlice) < len(defaultInput) {
		return fmt.Errorf("input buffer too small: got %d elements, need %d", len(inSlice), len(defaultInput))
	}
	copy(inSlice, defaultInput)

	if err := plan.ExecuteSync(); err != nil {
		return fmt.Errorf("execute plan: %w", err)
	}

	outSlice := outBuf.Float32()
	if len(outSlice) < len(defaultInput) {
		return fmt.Errorf("output buffer too small: got %d elements, need %d", len(outSlice), len(defaultInput))
	}

	fmt.Printf("platform: %s (id=%d)\n", plat, plan.Platform())
	fmt.Printf("mode:     plan\n")
	fmt.Printf("dims:     x=%v y=%v (w,h,c,n)\n", inDims, outDims)
	fmt.Printf("input:    %v\n", defaultInput)
	fmt.Printf("output:   %v\n", outSlice[:len(defaultInput)])
	return nil
}

func runEval(plat espresso.Platform, netPath string) error {
	ctx, err := espresso.Open(espresso.WithPlatform(plat))
	if err != nil {
		return fmt.Errorf("open context: %w", err)
	}
	defer ctx.Close()

	net, err := ctx.LoadNetworkFromFile(netPath)
	if err != nil {
		return fmt.Errorf("load network: %w", err)
	}
	defer net.Close()

	shape := espresso.Shape{
		Batch:    1,
		Channels: 1,
		Height:   1,
		Width:    len(defaultInput),
	}

	frame := espresso.NewFrame()
	if err := frame.SetInput("x", defaultInput, shape); err != nil {
		return fmt.Errorf("set input: %w", err)
	}
	if err := net.Eval(frame); err != nil {
		return fmt.Errorf("eval: %w", err)
	}

	out, err := frame.Output("y")
	if err != nil {
		return fmt.Errorf("read output: %w", err)
	}
	if len(out) > len(defaultInput) {
		out = out[:len(defaultInput)]
	}

	dims := [4]int{shape.Width, shape.Height, shape.Channels, shape.Batch}
	fmt.Printf("platform: %s (id=%d)\n", plat, ctx.Platform())
	fmt.Printf("mode:     eval\n")
	fmt.Printf("dims:     x=%v y=%v (w,h,c,n)\n", dims, dims)
	fmt.Printf("input:    %v\n", defaultInput)
	fmt.Printf("output:   %v\n", out)
	return nil
}
