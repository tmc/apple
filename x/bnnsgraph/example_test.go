//go:build darwin

package bnnsgraph_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/tmc/apple/x/bnnsgraph"
	"github.com/tmc/apple/x/coremlcompiler"
)

func Example() {
	dir, err := os.MkdirTemp("", "bnnsgraph-example-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	// Build a minimal ReLU model in pure Go.
	vt := f32TensorVT(1, 4)
	prog := &coremlcompiler.Program{
		Functions: map[string]*coremlcompiler.Function{
			"main": {
				Inputs: []coremlcompiler.NamedValueType{{Name: "x", Type: vt}},
				OpSet:  "CoreML8",
				BlockSpecializations: map[string]*coremlcompiler.Block{
					"CoreML8": {
						Operations: []*coremlcompiler.Operation{{
							Type:    "relu",
							Inputs:  map[string]*coremlcompiler.Argument{"x": refArg("x")},
							Outputs: []coremlcompiler.NamedValueType{{Name: "y", Type: vt}},
						}},
						Outputs: []string{"y"},
					},
				},
			},
		},
	}
	inDesc, err := coremlcompiler.TensorFeatureDescription("x", "fp32", []int64{1, 4})
	if err != nil {
		panic(err)
	}
	outDesc, err := coremlcompiler.TensorFeatureDescription("y", "fp32", []int64{1, 4})
	if err != nil {
		panic(err)
	}
	bundle := filepath.Join(dir, "relu.mlmodelc")
	err = coremlcompiler.CompileProgram(prog, 9, coremlcompiler.ModelDescription{
		Inputs:  []coremlcompiler.FeatureDescription{inDesc},
		Outputs: []coremlcompiler.FeatureDescription{outDesc},
	}, "", bundle)
	if err != nil {
		panic(err)
	}

	g, err := bnnsgraph.CompileFromFile(bundle, &bnnsgraph.CompileOptions{SingleThread: true})
	if err != nil {
		panic(err)
	}
	defer g.Close()

	ctx, err := g.NewContext()
	if err != nil {
		panic(err)
	}
	defer ctx.Close()

	ws := bnnsgraph.NewWorkspace(ctx.WorkspaceSize())
	in := []float32{-2, -0.5, 0, 3.5}
	out := make([]float32, 4)
	args := []bnnsgraph.Argument{
		bnnsgraph.Float32Arg(out),
		bnnsgraph.Float32Arg(in),
	}
	if err := ctx.Execute(args, ws); err != nil {
		panic(err)
	}
	fmt.Printf("inputs=%v outputs=%v y=%v\n", g.InputNames(), g.OutputNames(), out)
	// Output:
	// inputs=[x] outputs=[y] y=[0 0 0 3.5]
}
