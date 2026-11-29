//go:build darwin

package bnnsgraph_test

import (
	"encoding/binary"
	"math"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/tmc/apple/accelerate"
	"github.com/tmc/apple/x/bnnsgraph"
	"github.com/tmc/apple/x/coremlcompiler"
)

func f32TensorVT(dims ...uint64) *coremlcompiler.ValueType {
	d := make([]coremlcompiler.Dimension, len(dims))
	for i, v := range dims {
		d[i] = coremlcompiler.Dimension{Constant: v}
	}
	return &coremlcompiler.ValueType{
		TensorType: &coremlcompiler.TensorType{
			DataType:   coremlcompiler.DataTypeFloat32,
			Rank:       int64(len(dims)),
			Dimensions: d,
		},
	}
}

func f32Bytes(vals []float32) []byte {
	b := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(v))
	}
	return b
}

func stringVal(s string) *coremlcompiler.Value {
	return &coremlcompiler.Value{
		Type: &coremlcompiler.ValueType{
			TensorType: &coremlcompiler.TensorType{DataType: coremlcompiler.DataTypeString},
		},
		Immediate: &coremlcompiler.ImmediateValue{
			Tensor: &coremlcompiler.TensorValue{Strings: []string{s}},
		},
	}
}

func blobConstOp(name string, vt *coremlcompiler.ValueType, ref coremlcompiler.BlobRef) *coremlcompiler.Operation {
	return &coremlcompiler.Operation{
		Type: "const",
		Attributes: map[string]*coremlcompiler.Value{
			"name": stringVal(name),
			"val": {
				Type:     vt,
				BlobFile: &coremlcompiler.BlobFileValue{FileName: ref.Path, Offset: ref.Offset},
			},
		},
		Outputs: []coremlcompiler.NamedValueType{{Name: name, Type: vt}},
	}
}

func refArg(name string) *coremlcompiler.Argument {
	return &coremlcompiler.Argument{Bindings: []coremlcompiler.Binding{{Name: name}}}
}

// compileLinearModel builds a small fp32 linear + relu model (y = relu(x*W^T + b))
// as an .mlmodelc bundle in dir and returns the bundle path, weights, and bias.
func compileLinearModel(t testing.TB, dir string, inDim, outDim int) (string, []float32, []float32) {
	t.Helper()
	w := make([]float32, outDim*inDim)
	for r := range outDim {
		for c := range inDim {
			w[r*inDim+c] = float32(((r*7+c*13)%19)-9) * 0.05
		}
	}
	b := make([]float32, outDim)
	for r := range outDim {
		b[r] = float32((r%5)-2) * 0.1
	}

	files, refs, err := coremlcompiler.BuildWeights([]coremlcompiler.WeightTensor{
		{Name: "w", DType: coremlcompiler.BlobDataTypeFloat32, Data: f32Bytes(w)},
		{Name: "b", DType: coremlcompiler.BlobDataTypeFloat32, Data: f32Bytes(b)},
	}, coremlcompiler.BlobLayoutSingleFile)
	if err != nil {
		t.Fatalf("BuildWeights: %v", err)
	}
	weightRoot := filepath.Join(dir, "weights")
	if err := coremlcompiler.WriteWeightRoot(weightRoot, files); err != nil {
		t.Fatalf("WriteWeightRoot: %v", err)
	}

	prog := &coremlcompiler.Program{
		Functions: map[string]*coremlcompiler.Function{
			"main": {
				Inputs: []coremlcompiler.NamedValueType{
					{Name: "x", Type: f32TensorVT(1, uint64(inDim))},
				},
				OpSet: "CoreML8",
				BlockSpecializations: map[string]*coremlcompiler.Block{
					"CoreML8": {
						Operations: []*coremlcompiler.Operation{
							blobConstOp("w", f32TensorVT(uint64(outDim), uint64(inDim)), refs["w"]),
							blobConstOp("b", f32TensorVT(uint64(outDim)), refs["b"]),
							{
								Type: "linear",
								Inputs: map[string]*coremlcompiler.Argument{
									"x":      refArg("x"),
									"weight": refArg("w"),
									"bias":   refArg("b"),
								},
								Outputs: []coremlcompiler.NamedValueType{
									{Name: "h", Type: f32TensorVT(1, uint64(outDim))},
								},
							},
							{
								Type:    "relu",
								Inputs:  map[string]*coremlcompiler.Argument{"x": refArg("h")},
								Outputs: []coremlcompiler.NamedValueType{{Name: "y", Type: f32TensorVT(1, uint64(outDim))}},
							},
						},
						Outputs: []string{"y"},
					},
				},
			},
		},
	}

	inDesc, err := coremlcompiler.TensorFeatureDescription("x", "fp32", []int64{1, int64(inDim)})
	if err != nil {
		t.Fatalf("TensorFeatureDescription(x): %v", err)
	}
	outDesc, err := coremlcompiler.TensorFeatureDescription("y", "fp32", []int64{1, int64(outDim)})
	if err != nil {
		t.Fatalf("TensorFeatureDescription(y): %v", err)
	}
	desc := coremlcompiler.ModelDescription{
		Inputs:  []coremlcompiler.FeatureDescription{inDesc},
		Outputs: []coremlcompiler.FeatureDescription{outDesc},
	}

	bundle := filepath.Join(dir, "linear.mlmodelc")
	if err := coremlcompiler.CompileProgram(prog, 9, desc, weightRoot, bundle); err != nil {
		t.Fatalf("CompileProgram: %v", err)
	}
	return bundle, w, b
}

func referenceLinearReLU(x, w, b []float32, inDim, outDim int) []float32 {
	y := make([]float32, outDim)
	for r := range outDim {
		sum := float64(b[r])
		for c := range inDim {
			sum += float64(x[c]) * float64(w[r*inDim+c])
		}
		if sum < 0 {
			sum = 0
		}
		y[r] = float32(sum)
	}
	return y
}

func TestGraphCompileExecuteAndZeroAllocs(t *testing.T) {
	const inDim, outDim = 64, 32
	dir := t.TempDir()
	bundle, w, b := compileLinearModel(t, dir, inDim, outDim)

	g, err := bnnsgraph.CompileFromFile(bundle, &bnnsgraph.CompileOptions{
		SingleThread:           true,
		OptimizationPreference: accelerate.BNNSGraphOptimizationPreferencePerformance,
	})
	if err != nil {
		t.Fatalf("CompileFromFile: %v", err)
	}
	defer g.Close()

	if g.Size() <= 0 {
		t.Fatalf("Size() = %d, want > 0", g.Size())
	}
	if got, want := g.InputNames(), []string{"x"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("InputNames() = %v, want %v", got, want)
	}
	if got, want := g.OutputNames(), []string{"y"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("OutputNames() = %v, want %v", got, want)
	}
	if got, want := g.ArgumentNames(), []string{"y", "x"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ArgumentNames() = %v, want %v", got, want)
	}
	if pos, ok := g.ArgumentPosition("y"); !ok || pos != 0 {
		t.Fatalf("ArgumentPosition(y) = (%d, %v), want (0, true)", pos, ok)
	}
	if pos, ok := g.ArgumentPosition("x"); !ok || pos != 1 {
		t.Fatalf("ArgumentPosition(x) = (%d, %v), want (1, true)", pos, ok)
	}

	ctx, err := g.NewContext()
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	defer ctx.Close()

	inTensor, err := ctx.Tensor("x")
	if err != nil {
		t.Fatalf("Tensor(x): %v", err)
	}
	if inTensor.Rank != 2 || inTensor.Shape[0] != 1 || inTensor.Shape[1] != inDim {
		t.Fatalf("Tensor(x) rank=%d shape=%v, want rank=2 shape=[1 %d]", inTensor.Rank, inTensor.Shape[:2], inDim)
	}

	wsSize := ctx.WorkspaceSize()
	t.Logf("compiled graph=%d bytes, workspace=%d bytes, functions=%v", g.Size(), wsSize, g.FunctionNames())
	ws := bnnsgraph.NewWorkspace(wsSize)

	x := make([]float32, inDim)
	for i := range x {
		x[i] = float32(i%11-5) * 0.25
	}
	y := make([]float32, outDim)
	args := []bnnsgraph.Argument{
		bnnsgraph.Float32Arg(y),
		bnnsgraph.Float32Arg(x),
	}

	if err := ctx.Execute(args, ws); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	want := referenceLinearReLU(x, w, b, inDim, outDim)
	var maxErr float64
	for i := range y {
		diff := math.Abs(float64(y[i] - want[i]))
		if diff > maxErr {
			maxErr = diff
		}
	}
	t.Logf("max abs error vs fp64 ref: %.3e", maxErr)
	if maxErr > 1e-5 {
		t.Fatalf("max abs error = %v, want <= 1e-5", maxErr)
	}

	// Verify zero heap allocations per Execute call.
	allocs := testing.AllocsPerRun(100, func() {
		if err := ctx.Execute(args, ws); err != nil {
			t.Fatalf("Execute in AllocsPerRun: %v", err)
		}
	})
	t.Logf("Execute allocs/run: %.2f", allocs)
	if allocs != 0 {
		t.Fatalf("Execute allocated %.2f times/run, want 0", allocs)
	}
}

func TestCompileOutputPathMmap(t *testing.T) {
	dir := t.TempDir()
	bundle, _, _ := compileLinearModel(t, dir, 16, 8)
	outIR := filepath.Join(dir, "compiled.bnnsir")

	g, err := bnnsgraph.CompileFromFile(bundle, &bnnsgraph.CompileOptions{
		OutputPath: outIR,
	})
	if err != nil {
		t.Fatalf("CompileFromFile(OutputPath): %v", err)
	}
	ctx, err := g.NewContext()
	if err != nil {
		g.Close()
		t.Fatalf("NewContext: %v", err)
	}
	ws := bnnsgraph.NewWorkspace(ctx.WorkspaceSize())
	x := make([]float32, 16)
	y := make([]float32, 8)
	args := []bnnsgraph.Argument{bnnsgraph.Float32Arg(y), bnnsgraph.Float32Arg(x)}
	if err := ctx.Execute(args, ws); err != nil {
		t.Fatalf("Execute(mmap): %v", err)
	}
	if err := ctx.Close(); err != nil {
		t.Fatalf("ctx.Close: %v", err)
	}
	if err := g.Close(); err != nil {
		t.Fatalf("g.Close(munmap): %v", err)
	}
}

func TestErrorCases(t *testing.T) {
	if _, err := bnnsgraph.CompileFromFile("", nil); err == nil {
		t.Error("CompileFromFile(\"\") = nil, want error")
	}
	if _, err := bnnsgraph.CompileFromFile(filepath.Join(t.TempDir(), "missing.mlmodelc"), nil); err == nil {
		t.Error("CompileFromFile(missing) = nil, want error")
	}

	dir := t.TempDir()
	bundle, _, _ := compileLinearModel(t, dir, 16, 8)
	g, err := bnnsgraph.CompileFromFile(bundle, nil)
	if err != nil {
		t.Fatalf("CompileFromFile: %v", err)
	}
	ctx, err := g.NewContext()
	if err != nil {
		g.Close()
		t.Fatalf("NewContext: %v", err)
	}

	x := make([]float32, 16)
	y := make([]float32, 8)
	args := []bnnsgraph.Argument{bnnsgraph.Float32Arg(y), bnnsgraph.Float32Arg(x)}

	// Unaligned workspace must be rejected cleanly.
	unaligned := bnnsgraph.NewWorkspace(max(ctx.WorkspaceSize(), 64) + 64)
	if err := ctx.Execute(args, unaligned[1:]); err == nil {
		t.Error("Execute(unaligned workspace) = nil, want error")
	}

	// Empty args must be rejected.
	if err := ctx.Execute(nil, nil); err == nil {
		t.Error("Execute(nil args) = nil, want error")
	}

	// Double close is safe; Execute after close fails.
	if err := ctx.Close(); err != nil {
		t.Fatalf("ctx.Close: %v", err)
	}
	if err := ctx.Close(); err != nil {
		t.Fatalf("second ctx.Close: %v", err)
	}
	if err := ctx.Execute(args, nil); err == nil {
		t.Error("Execute after Close = nil, want error")
	}

	if err := g.Close(); err != nil {
		t.Fatalf("g.Close: %v", err)
	}
	if err := g.Close(); err != nil {
		t.Fatalf("second g.Close: %v", err)
	}
	if _, err := g.NewContext(); err == nil {
		t.Error("NewContext after Close = nil, want error")
	}
}

func BenchmarkContextExecute(b *testing.B) {
	const inDim, outDim = 256, 256
	dir := b.TempDir()
	bundle, _, _ := compileLinearModel(b, dir, inDim, outDim)

	g, err := bnnsgraph.CompileFromFile(bundle, &bnnsgraph.CompileOptions{SingleThread: true})
	if err != nil {
		b.Fatalf("CompileFromFile: %v", err)
	}
	defer g.Close()

	ctx, err := g.NewContext()
	if err != nil {
		b.Fatalf("NewContext: %v", err)
	}
	defer ctx.Close()

	ws := bnnsgraph.NewWorkspace(ctx.WorkspaceSize())
	x := make([]float32, inDim)
	y := make([]float32, outDim)
	args := []bnnsgraph.Argument{bnnsgraph.Float32Arg(y), bnnsgraph.Float32Arg(x)}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if err := ctx.Execute(args, ws); err != nil {
			b.Fatal(err)
		}
	}
}
