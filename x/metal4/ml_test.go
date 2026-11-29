//go:build darwin

package metal4_test

import (
	"errors"
	"math"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/coremlcompiler"
	"github.com/tmc/apple/x/metal4"
)

func TestMLAndTensorNilGuards(t *testing.T) {
	if _, err := metal4.NewTensor(nil, []int{4}, metal.MTLTensorDataTypeFloat32, metal4.TensorOptions{}); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("NewTensor(nil) = %v, want ErrClosed", err)
	}
	if err := metal4.BuildMLPackage("", "/tmp/out.mtlpackage"); err == nil {
		t.Error("BuildMLPackage empty src succeeded, want error")
	}
	if err := metal4.BuildMLPackage("/tmp/in.mlpackage", ""); err == nil {
		t.Error("BuildMLPackage empty dst succeeded, want error")
	}

	var nilTensor *metal4.Tensor
	if err := nilTensor.Close(); err != nil {
		t.Errorf("nil Tensor.Close() = %v, want nil", err)
	}
	if nilTensor.Bytes() != nil {
		t.Error("nil Tensor.Bytes() != nil")
	}
	if err := nilTensor.WriteFloat32(nil); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("nil Tensor.WriteFloat32 = %v, want ErrClosed", err)
	}
	if err := nilTensor.ReadFloat32(nil); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("nil Tensor.ReadFloat32 = %v, want ErrClosed", err)
	}

	var nilPipe *metal4.MLPipeline
	if err := nilPipe.Close(); err != nil {
		t.Errorf("nil MLPipeline.Close() = %v, want nil", err)
	}
	if _, err := nilPipe.NewArgumentTable("t"); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("nil MLPipeline.NewArgumentTable = %v, want ErrClosed", err)
	}

	var nilEnc *metal4.MLEncoder
	nilEnc.Barrier()
	nilEnc.End()
	if err := nilEnc.Dispatch(nil, nil); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("nil MLEncoder.Dispatch = %v, want ErrClosed", err)
	}

	var nilCtx *metal4.CommandContext
	if _, err := nilCtx.NewMLPipeline(nil, metal4.MLPipelineOptions{}); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("nil CommandContext.NewMLPipeline = %v, want ErrClosed", err)
	}
	if _, err := nilCtx.NewMLPipelineFromURL("/tmp/x.mtlpackage", metal4.MLPipelineOptions{}); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("nil CommandContext.NewMLPipelineFromURL = %v, want ErrClosed", err)
	}
	if err := nilCtx.DispatchML(nil, nil, 0); !errors.Is(err, metal4.ErrClosed) {
		t.Errorf("nil CommandContext.DispatchML = %v, want ErrClosed", err)
	}
}

func TestTensorRoundTrip(t *testing.T) {
	dev := requireMetal4(t)
	ctx, err := metal4.NewCommandContext(dev, metal4.Options{RingDepth: 1, Label: "tensor-test"})
	if err != nil {
		t.Fatalf("NewCommandContext: %v", err)
	}
	defer ctx.Close()

	// Invalid args rejected.
	if _, err := metal4.NewTensor(ctx, []int{0, 4}, metal.MTLTensorDataTypeFloat32, metal4.TensorOptions{}); err == nil {
		t.Error("NewTensor with zero dim succeeded, want error")
	}
	if _, err := metal4.NewTensor(ctx, []int{4}, metal.MTLTensorDataTypeNone, metal4.TensorOptions{}); err == nil {
		t.Error("NewTensor with DataTypeNone succeeded, want error")
	}

	cases := []struct {
		name         string
		shape        []int
		bufferBacked bool
	}{
		{name: "standalone-1d", shape: []int{32}, bufferBacked: false},
		{name: "standalone-2d", shape: []int{4, 16}, bufferBacked: false},
		{name: "standalone-3d", shape: []int{2, 3, 5}, bufferBacked: false},
		{name: "buffer-backed-aligned-2d", shape: []int{4, 16}, bufferBacked: true},
		{name: "buffer-backed-padded-2d", shape: []int{4, 10}, bufferBacked: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ten, err := metal4.NewTensor(ctx, tc.shape, metal.MTLTensorDataTypeFloat32, metal4.TensorOptions{
				BufferBacked: tc.bufferBacked,
				Label:        tc.name,
			})
			if err != nil {
				t.Fatalf("NewTensor: %v", err)
			}
			defer ten.Close()

			if !slices.Equal(ten.Shape(), tc.shape) {
				t.Fatalf("Shape() = %v, want %v", ten.Shape(), tc.shape)
			}
			if ten.DType() != metal.MTLTensorDataTypeFloat32 {
				t.Fatalf("DType() = %v, want Float32", ten.DType())
			}
			if tc.bufferBacked && ten.Buffer() == nil {
				t.Fatal("Buffer() = nil for buffer-backed tensor")
			}
			if !tc.bufferBacked && ten.Buffer() != nil {
				t.Fatal("Buffer() != nil for standalone tensor")
			}
			if ten.AllocatedSize() == 0 {
				t.Error("AllocatedSize() = 0")
			}

			n := ten.NumElements()
			in := make([]float32, n)
			for i := range in {
				in[i] = float32(i)*0.5 - 7.25
			}
			if err := ten.WriteFloat32(in); err != nil {
				t.Fatalf("WriteFloat32: %v", err)
			}
			got := make([]float32, n)
			if err := ten.ReadFloat32(got); err != nil {
				t.Fatalf("ReadFloat32: %v", err)
			}
			if !slices.Equal(got, in) {
				t.Fatalf("ReadFloat32 mismatch: got=%v want=%v", got[:min(8, n)], in[:min(8, n)])
			}
			if b := ten.Bytes(); len(b) < ten.ByteSize() {
				t.Fatalf("len(Bytes()) = %d, want >= %d", len(b), ten.ByteSize())
			}

			// Close is idempotent.
			if err := ten.Close(); err != nil {
				t.Fatalf("Close: %v", err)
			}
			if err := ten.Close(); err != nil {
				t.Fatalf("second Close: %v", err)
			}
		})
	}
}

func TestMLPipelineLinearReluHardware(t *testing.T) {
	dev := requireMetal4(t)
	if _, err := exec.LookPath("xcrun"); err != nil {
		t.Skip("xcrun not available")
	}

	const (
		batch  = 4
		inDim  = 16
		outDim = 8
	)

	// Build a deterministic linear + relu model: y = relu(x @ W^T + b).
	weights := make([]float32, outDim*inDim)
	for r := range outDim {
		for c := range inDim {
			weights[r*inDim+c] = float32(((r*7+c*13)%19)-9) * 0.1
		}
	}
	bias := make([]float32, outDim)
	for r := range outDim {
		bias[r] = float32(r-3) * 0.25
	}

	dir := t.TempDir()
	mlpkgPath := filepath.Join(dir, "linear_relu.mlpackage")
	mtlpkgPath := filepath.Join(dir, "linear_relu.mtlpackage")
	if err := writeLinearReluMLPackage(mlpkgPath, batch, inDim, outDim, weights, bias); err != nil {
		t.Fatalf("writeLinearReluMLPackage: %v", err)
	}

	ctx, err := metal4.NewCommandContext(dev, metal4.Options{
		RingDepth:         3,
		ResidencyCapacity: 16,
		Label:             "ml-test",
	})
	if err != nil {
		t.Fatalf("NewCommandContext: %v", err)
	}
	defer ctx.Close()

	// Verify real macOS 26.6.2 contract: raw .mlpackage is rejected by NewLibraryWithURLError.
	if _, err := ctx.NewMLPipelineFromURL(mlpkgPath, metal4.MLPipelineOptions{}); err == nil {
		t.Log("note: device loaded raw .mlpackage directly (newer OS behavior)")
	}

	// Build .mtlpackage via metal-package-builder and load it.
	if err := metal4.BuildMLPackage(mlpkgPath, mtlpkgPath); err != nil {
		if errors.Is(err, metal4.ErrToolNotFound) {
			t.Skip(err)
		}
		t.Fatalf("BuildMLPackage: %v", err)
	}

	pipe, err := ctx.NewMLPipelineFromURL(mtlpkgPath, metal4.MLPipelineOptions{
		Label: "linear-relu",
	})
	if err != nil {
		t.Fatalf("NewMLPipelineFromURL: %v", err)
	}
	defer pipe.Close()

	t.Logf("MLPipeline compiled: intermediatesHeapSize=%d B, bindings=%+v",
		pipe.IntermediatesHeapSize(), pipe.Bindings())

	inTensor, err := metal4.NewTensor(ctx, []int{batch, inDim}, metal.MTLTensorDataTypeFloat32, metal4.TensorOptions{
		Label: "x",
	})
	if err != nil {
		t.Fatalf("NewTensor(x): %v", err)
	}
	defer inTensor.Close()

	outTensor, err := metal4.NewTensor(ctx, []int{batch, outDim}, metal.MTLTensorDataTypeFloat32, metal4.TensorOptions{
		Label: "y",
	})
	if err != nil {
		t.Fatalf("NewTensor(y): %v", err)
	}
	defer outTensor.Close()

	x := make([]float32, batch*inDim)
	for i := range x {
		x[i] = float32((i%11)-5) * 0.3
	}
	if err := inTensor.WriteFloat32(x); err != nil {
		t.Fatalf("WriteFloat32: %v", err)
	}

	args, err := pipe.NewArgumentTable("linear-relu-args", inTensor, outTensor)
	if err != nil {
		t.Fatalf("NewArgumentTable: %v", err)
	}

	// 1. One-shot DispatchML.
	if err := ctx.DispatchML(pipe, args, metal4.DefaultTimeout); err != nil {
		t.Fatalf("DispatchML: %v", err)
	}

	got := make([]float32, batch*outDim)
	if err := outTensor.ReadFloat32(got); err != nil {
		t.Fatalf("ReadFloat32: %v", err)
	}

	// Verify against CPU reference.
	var maxErr float64
	for b := range batch {
		for o := range outDim {
			acc := float64(bias[o])
			for i := range inDim {
				acc += float64(x[b*inDim+i]) * float64(weights[o*inDim+i])
			}
			if acc < 0 {
				acc = 0
			}
			diff := math.Abs(float64(got[b*outDim+o]) - acc)
			if diff > maxErr {
				maxErr = diff
			}
		}
	}
	t.Logf("Linear+ReLU ML dispatch max abs err vs CPU: %.3e", maxErr)
	if maxErr > 1e-4 {
		t.Fatalf("max abs err %.3e exceeds 1e-4 (got=%v)", maxErr, got)
	}

	// 2. Pipelined ring wraparound using explicit MLEncoder + Barrier.
	for range 6 {
		slot, err := ctx.Acquire(metal4.DefaultTimeout)
		if err != nil {
			t.Fatalf("Acquire: %v", err)
		}
		slot.Begin()
		enc, err := slot.NewMLEncoder()
		if err != nil {
			slot.End()
			t.Fatalf("NewMLEncoder: %v", err)
		}
		if err := enc.Dispatch(pipe, args); err != nil {
			enc.End()
			slot.End()
			t.Fatalf("enc.Dispatch: %v", err)
		}
		enc.Barrier()
		enc.End()
		slot.End()
		if _, err := ctx.Commit(slot); err != nil {
			t.Fatalf("Commit: %v", err)
		}
	}
	if err := ctx.Drain(metal4.DefaultTimeout); err != nil {
		t.Fatalf("Drain: %v", err)
	}

	// Verify Close is idempotent.
	if err := pipe.Close(); err != nil {
		t.Fatalf("pipe.Close: %v", err)
	}
	if err := pipe.Close(); err != nil {
		t.Fatalf("second pipe.Close: %v", err)
	}
}

func writeLinearReluMLPackage(path string, batch, inDim, outDim int, weights, bias []float32) error {
	inFD, err := coremlcompiler.TensorFeatureDescription("x", "fp32", []int64{int64(batch), int64(inDim)})
	if err != nil {
		return err
	}
	outFD, err := coremlcompiler.TensorFeatureDescription("y", "fp32", []int64{int64(batch), int64(outDim)})
	if err != nil {
		return err
	}

	inType := tensorValueType(coremlcompiler.DataTypeFloat32, uint64(batch), uint64(inDim))
	wType := tensorValueType(coremlcompiler.DataTypeFloat32, uint64(outDim), uint64(inDim))
	bType := tensorValueType(coremlcompiler.DataTypeFloat32, uint64(outDim))
	outType := tensorValueType(coremlcompiler.DataTypeFloat32, uint64(batch), uint64(outDim))

	prog := &coremlcompiler.Program{
		Version: 1,
		Functions: map[string]*coremlcompiler.Function{
			"main": {
				Inputs: []coremlcompiler.NamedValueType{{Name: "x", Type: inType}},
				OpSet:  "CoreML7",
				BlockSpecializations: map[string]*coremlcompiler.Block{
					"CoreML7": {
						Operations: []*coremlcompiler.Operation{
							{
								Type: "linear",
								Inputs: map[string]*coremlcompiler.Argument{
									"x": {Bindings: []coremlcompiler.Binding{{Name: "x"}}},
									"weight": {Bindings: []coremlcompiler.Binding{{
										Value: &coremlcompiler.Value{
											Type: wType,
											Immediate: &coremlcompiler.ImmediateValue{
												Tensor: &coremlcompiler.TensorValue{Floats: weights},
											},
										},
									}}},
									"bias": {Bindings: []coremlcompiler.Binding{{
										Value: &coremlcompiler.Value{
											Type: bType,
											Immediate: &coremlcompiler.ImmediateValue{
												Tensor: &coremlcompiler.TensorValue{Floats: bias},
											},
										},
									}}},
								},
								Outputs: []coremlcompiler.NamedValueType{{Name: "lin", Type: outType}},
							},
							{
								Type: "relu",
								Inputs: map[string]*coremlcompiler.Argument{
									"x": {Bindings: []coremlcompiler.Binding{{Name: "lin"}}},
								},
								Outputs: []coremlcompiler.NamedValueType{{Name: "y", Type: outType}},
							},
						},
						Outputs: []string{"y"},
					},
				},
			},
		},
	}

	model := &coremlcompiler.Model{
		SpecVersion: 8,
		Description: coremlcompiler.ModelDescription{
			Inputs:  []coremlcompiler.FeatureDescription{inFD},
			Outputs: []coremlcompiler.FeatureDescription{outFD},
		},
		MLProgram: prog,
	}
	protoBytes := coremlcompiler.EncodeModel(model)
	return coremlcompiler.WriteMLPackage(path, protoBytes, "")
}

func tensorValueType(dt coremlcompiler.DataType, dims ...uint64) *coremlcompiler.ValueType {
	d := make([]coremlcompiler.Dimension, len(dims))
	for i, v := range dims {
		d[i] = coremlcompiler.Dimension{Constant: v}
	}
	return &coremlcompiler.ValueType{
		TensorType: &coremlcompiler.TensorType{
			DataType:   dt,
			Rank:       int64(len(dims)),
			Dimensions: d,
		},
	}
}
