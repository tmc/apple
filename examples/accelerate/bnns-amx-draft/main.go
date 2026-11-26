//go:build darwin

// Command bnns-amx-draft builds a batch=1 residual MLP draft block in pure Go
// via x/coremlcompiler, compiles and runs it on Apple Silicon CPU/AMX via
// x/bnnsgraph with a preallocated workspace (zero heap allocations per step),
// and compares numerical parity and per-step latency against a Metal GPU
// compute shader and a float64 CPU reference.
//
//	go run ./examples/accelerate/bnns-amx-draft
//	go run ./examples/accelerate/bnns-amx-draft -dim 256 -hidden 1024 -iters 500
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
	"unsafe"

	"github.com/tmc/apple/accelerate"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/bnnsgraph"
	"github.com/tmc/apple/x/coremlcompiler"
)

const metalMLPShader = `
#include <metal_stdlib>
using namespace metal;

struct LayerParams {
	uint inDim;
	uint outDim;
};

kernel void linear_relu(
	device const float *x [[buffer(0)]],
	device const float *w [[buffer(1)]],
	device const float *b [[buffer(2)]],
	device float *h [[buffer(3)]],
	constant LayerParams &p [[buffer(4)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= p.outDim) {
		return;
	}
	float acc = b[gid];
	uint row = gid * p.inDim;
	for (uint i = 0; i < p.inDim; i++) {
		acc = fma(x[i], w[row + i], acc);
	}
	h[gid] = acc > 0.0f ? acc : 0.0f;
}

kernel void linear_residual(
	device const float *h [[buffer(0)]],
	device const float *w [[buffer(1)]],
	device const float *b [[buffer(2)]],
	device const float *res [[buffer(3)]],
	device float *y [[buffer(4)]],
	constant LayerParams &p [[buffer(5)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= p.outDim) {
		return;
	}
	float acc = b[gid];
	uint row = gid * p.inDim;
	for (uint i = 0; i < p.inDim; i++) {
		acc = fma(h[i], w[row + i], acc);
	}
	y[gid] = acc + res[gid];
}
`

type layerParams struct {
	InDim  uint32
	OutDim uint32
}

type draftWeights struct {
	Dim    int
	Hidden int
	W1     []float32 // [Hidden, Dim]
	B1     []float32 // [Hidden]
	W2     []float32 // [Dim, Hidden]
	B2     []float32 // [Dim]
}

type latencyStats struct {
	MeanUS float64
	P50US  float64
	P95US  float64
	P99US  float64
}

type runReport struct {
	Dim           int
	Hidden        int
	Iters         int
	GraphBytes    int
	WorkspaceSize int

	BNNSAllocsPerStep float64
	BNNSLatency       latencyStats
	MetalLatency      latencyStats
	RefLatency        latencyStats

	BNNSMaxAbsErr  float64
	MetalMaxAbsErr float64
	ParityMaxDiff  float64
}

func makeWeights(dim, hidden int) draftWeights {
	scale1 := float32(1.0 / math.Sqrt(float64(dim)))
	scale2 := float32(1.0 / math.Sqrt(float64(hidden)))

	w1 := make([]float32, hidden*dim)
	for r := range hidden {
		for c := range dim {
			v := float32(((r*31+c*17)%251)-125) / 125.0
			w1[r*dim+c] = v * scale1
		}
	}
	b1 := make([]float32, hidden)
	for r := range hidden {
		b1[r] = float32(((r*13)%41)-20) * 0.005
	}
	w2 := make([]float32, dim*hidden)
	for r := range dim {
		for c := range hidden {
			v := float32(((r*23+c*29)%251)-125) / 125.0
			w2[r*hidden+c] = v * scale2
		}
	}
	b2 := make([]float32, dim)
	for r := range dim {
		b2[r] = float32(((r*19)%37)-18) * 0.005
	}
	return draftWeights{Dim: dim, Hidden: hidden, W1: w1, B1: b1, W2: w2, B2: b2}
}

func makeInput(dim int) []float32 {
	x := make([]float32, dim)
	for i := range dim {
		x[i] = float32(math.Sin(float64(i)*0.17)) * 0.75
	}
	return x
}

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

// compileDraftMLModelC emits a 2-layer batch=1 residual MLP:
//
//	h = relu(linear(x, w1, b1))
//	p = linear(h, w2, b2)
//	y = add(p, x)
func compileDraftMLModelC(dir string, w draftWeights) (string, error) {
	files, refs, err := coremlcompiler.BuildWeights([]coremlcompiler.WeightTensor{
		{Name: "w1", DType: coremlcompiler.BlobDataTypeFloat32, Data: f32Bytes(w.W1)},
		{Name: "b1", DType: coremlcompiler.BlobDataTypeFloat32, Data: f32Bytes(w.B1)},
		{Name: "w2", DType: coremlcompiler.BlobDataTypeFloat32, Data: f32Bytes(w.W2)},
		{Name: "b2", DType: coremlcompiler.BlobDataTypeFloat32, Data: f32Bytes(w.B2)},
	}, coremlcompiler.BlobLayoutSingleFile)
	if err != nil {
		return "", fmt.Errorf("build weights: %w", err)
	}
	weightRoot := filepath.Join(dir, "weights")
	if err := coremlcompiler.WriteWeightRoot(weightRoot, files); err != nil {
		return "", fmt.Errorf("write weights: %w", err)
	}

	dim := uint64(w.Dim)
	hid := uint64(w.Hidden)
	prog := &coremlcompiler.Program{
		Functions: map[string]*coremlcompiler.Function{
			"main": {
				Inputs: []coremlcompiler.NamedValueType{
					{Name: "x", Type: f32TensorVT(1, dim)},
				},
				OpSet: "CoreML8",
				BlockSpecializations: map[string]*coremlcompiler.Block{
					"CoreML8": {
						Operations: []*coremlcompiler.Operation{
							blobConstOp("w1", f32TensorVT(hid, dim), refs["w1"]),
							blobConstOp("b1", f32TensorVT(hid), refs["b1"]),
							blobConstOp("w2", f32TensorVT(dim, hid), refs["w2"]),
							blobConstOp("b2", f32TensorVT(dim), refs["b2"]),
							{
								Type: "linear",
								Inputs: map[string]*coremlcompiler.Argument{
									"x":      refArg("x"),
									"weight": refArg("w1"),
									"bias":   refArg("b1"),
								},
								Outputs: []coremlcompiler.NamedValueType{{Name: "h0", Type: f32TensorVT(1, hid)}},
							},
							{
								Type:    "relu",
								Inputs:  map[string]*coremlcompiler.Argument{"x": refArg("h0")},
								Outputs: []coremlcompiler.NamedValueType{{Name: "h", Type: f32TensorVT(1, hid)}},
							},
							{
								Type: "linear",
								Inputs: map[string]*coremlcompiler.Argument{
									"x":      refArg("h"),
									"weight": refArg("w2"),
									"bias":   refArg("b2"),
								},
								Outputs: []coremlcompiler.NamedValueType{{Name: "p", Type: f32TensorVT(1, dim)}},
							},
							{
								Type: "add",
								Inputs: map[string]*coremlcompiler.Argument{
									"x": refArg("p"),
									"y": refArg("x"),
								},
								Outputs: []coremlcompiler.NamedValueType{{Name: "y", Type: f32TensorVT(1, dim)}},
							},
						},
						Outputs: []string{"y"},
					},
				},
			},
		},
	}

	inDesc, err := coremlcompiler.TensorFeatureDescription("x", "fp32", []int64{1, int64(w.Dim)})
	if err != nil {
		return "", err
	}
	outDesc, err := coremlcompiler.TensorFeatureDescription("y", "fp32", []int64{1, int64(w.Dim)})
	if err != nil {
		return "", err
	}
	desc := coremlcompiler.ModelDescription{
		Inputs:  []coremlcompiler.FeatureDescription{inDesc},
		Outputs: []coremlcompiler.FeatureDescription{outDesc},
	}

	bundle := filepath.Join(dir, "draft_mlp.mlmodelc")
	if err := coremlcompiler.CompileProgram(prog, 9, desc, weightRoot, bundle); err != nil {
		return "", fmt.Errorf("compile program: %w", err)
	}
	return bundle, nil
}

func runReference(x []float32, w draftWeights, hBuf []float64, out []float32) {
	for r := range w.Hidden {
		sum := float64(w.B1[r])
		row := w.W1[r*w.Dim : (r+1)*w.Dim]
		for c := range w.Dim {
			sum += float64(x[c]) * float64(row[c])
		}
		if sum < 0 {
			sum = 0
		}
		hBuf[r] = sum
	}
	for r := range w.Dim {
		sum := float64(w.B2[r])
		row := w.W2[r*w.Hidden : (r+1)*w.Hidden]
		for c := range w.Hidden {
			sum += hBuf[c] * float64(row[c])
		}
		out[r] = float32(sum + float64(x[r]))
	}
}

type metalMLP struct {
	queue  metal.MTLCommandQueue
	pipe1  metal.MTLComputePipelineState
	pipe2  metal.MTLComputePipelineState
	xBuf   metal.MTLBuffer
	w1Buf  metal.MTLBuffer
	b1Buf  metal.MTLBuffer
	hBuf   metal.MTLBuffer
	w2Buf  metal.MTLBuffer
	b2Buf  metal.MTLBuffer
	yBuf   metal.MTLBuffer
	dim    int
	hidden int
}

func newMetalMLP(x []float32, w draftWeights) (*metalMLP, error) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return nil, fmt.Errorf("no default Metal device")
	}
	lib, err := dev.NewLibraryWithSourceOptionsError(metalMLPShader, nil)
	if err != nil {
		return nil, fmt.Errorf("compile metal shader: %w", err)
	}
	fn1 := lib.NewFunctionWithName("linear_relu")
	fn2 := lib.NewFunctionWithName("linear_residual")
	if fn1.GetID() == 0 || fn2.GetID() == 0 {
		return nil, fmt.Errorf("metal shader functions not found")
	}
	pipe1, err := dev.NewComputePipelineStateWithFunctionError(fn1)
	if err != nil {
		return nil, fmt.Errorf("pipe1: %w", err)
	}
	pipe2, err := dev.NewComputePipelineStateWithFunctionError(fn2)
	if err != nil {
		return nil, fmt.Errorf("pipe2: %w", err)
	}

	makeBuf := func(src []float32) metal.MTLBuffer {
		nBytes := uint(len(src) * 4)
		buf := dev.NewBufferWithLengthOptions(nBytes, metal.MTLResourceStorageModeShared)
		dst := unsafe.Slice((*float32)(buf.Contents()), len(src))
		copy(dst, src)
		return buf
	}

	return &metalMLP{
		queue:  dev.NewCommandQueue(),
		pipe1:  pipe1,
		pipe2:  pipe2,
		xBuf:   makeBuf(x),
		w1Buf:  makeBuf(w.W1),
		b1Buf:  makeBuf(w.B1),
		hBuf:   dev.NewBufferWithLengthOptions(uint(w.Hidden*4), metal.MTLResourceStorageModeShared),
		w2Buf:  makeBuf(w.W2),
		b2Buf:  makeBuf(w.B2),
		yBuf:   dev.NewBufferWithLengthOptions(uint(w.Dim*4), metal.MTLResourceStorageModeShared),
		dim:    w.Dim,
		hidden: w.Hidden,
	}, nil
}

func (m *metalMLP) step() {
	p1 := layerParams{InDim: uint32(m.dim), OutDim: uint32(m.hidden)}
	p2 := layerParams{InDim: uint32(m.hidden), OutDim: uint32(m.dim)}
	p1Bytes := unsafe.Slice((*byte)(unsafe.Pointer(&p1)), unsafe.Sizeof(p1))
	p2Bytes := unsafe.Slice((*byte)(unsafe.Pointer(&p2)), unsafe.Sizeof(p2))

	cb := m.queue.CommandBuffer()

	enc1 := cb.ComputeCommandEncoder()
	enc1.SetComputePipelineState(m.pipe1)
	enc1.SetBufferWithOffsetAtIndex(m.xBuf, 0, 0)
	enc1.SetBufferWithOffsetAtIndex(m.w1Buf, 0, 1)
	enc1.SetBufferWithOffsetAtIndex(m.b1Buf, 0, 2)
	enc1.SetBufferWithOffsetAtIndex(m.hBuf, 0, 3)
	enc1.SetBytesLengthAtIndex(p1Bytes, 4)
	tg1 := min(uint(m.hidden), 64)
	enc1.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(m.hidden), Height: 1, Depth: 1},
		metal.MTLSize{Width: tg1, Height: 1, Depth: 1},
	)
	enc1.EndEncoding()

	enc2 := cb.ComputeCommandEncoder()
	enc2.SetComputePipelineState(m.pipe2)
	enc2.SetBufferWithOffsetAtIndex(m.hBuf, 0, 0)
	enc2.SetBufferWithOffsetAtIndex(m.w2Buf, 0, 1)
	enc2.SetBufferWithOffsetAtIndex(m.b2Buf, 0, 2)
	enc2.SetBufferWithOffsetAtIndex(m.xBuf, 0, 3)
	enc2.SetBufferWithOffsetAtIndex(m.yBuf, 0, 4)
	enc2.SetBytesLengthAtIndex(p2Bytes, 5)
	tg2 := min(uint(m.dim), 64)
	enc2.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(m.dim), Height: 1, Depth: 1},
		metal.MTLSize{Width: tg2, Height: 1, Depth: 1},
	)
	enc2.EndEncoding()

	cb.Commit()
	cb.WaitUntilCompleted()
	runtime.KeepAlive(p1)
	runtime.KeepAlive(p2)
}

func (m *metalMLP) output() []float32 {
	out := make([]float32, m.dim)
	copy(out, unsafe.Slice((*float32)(m.yBuf.Contents()), m.dim))
	return out
}

func summarizeLatency(samples []time.Duration) latencyStats {
	sorted := make([]time.Duration, len(samples))
	copy(sorted, samples)
	slices.Sort(sorted)

	var sum time.Duration
	for _, d := range sorted {
		sum += d
	}
	pct := func(p float64) float64 {
		idx := int(math.Ceil(p*float64(len(sorted)))) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= len(sorted) {
			idx = len(sorted) - 1
		}
		return float64(sorted[idx].Nanoseconds()) / 1000.0
	}
	return latencyStats{
		MeanUS: float64(sum.Nanoseconds()) / float64(len(sorted)) / 1000.0,
		P50US:  pct(0.50),
		P95US:  pct(0.95),
		P99US:  pct(0.99),
	}
}

func maxAbsDiff(a, b []float32) float64 {
	var m float64
	for i := range a {
		d := math.Abs(float64(a[i] - b[i]))
		if d > m {
			m = d
		}
	}
	return m
}

func runBenchmark(dim, hidden, warmup, iters int, singleThread bool) (runReport, error) {
	dir, err := os.MkdirTemp("", "bnns-amx-draft-*")
	if err != nil {
		return runReport{}, err
	}
	defer os.RemoveAll(dir)

	w := makeWeights(dim, hidden)
	x := makeInput(dim)

	bundle, err := compileDraftMLModelC(dir, w)
	if err != nil {
		return runReport{}, err
	}

	g, err := bnnsgraph.CompileFromFile(bundle, &bnnsgraph.CompileOptions{
		SingleThread:           singleThread,
		OptimizationPreference: accelerate.BNNSGraphOptimizationPreferencePerformance,
	})
	if err != nil {
		return runReport{}, err
	}
	defer g.Close()

	ctx, err := g.NewContext()
	if err != nil {
		return runReport{}, err
	}
	defer ctx.Close()

	ws := bnnsgraph.NewWorkspace(ctx.WorkspaceSize())
	bnnsOut := make([]float32, dim)
	args := []bnnsgraph.Argument{
		bnnsgraph.Float32Arg(bnnsOut),
		bnnsgraph.Float32Arg(x),
	}

	for range warmup {
		if err := ctx.Execute(args, ws); err != nil {
			return runReport{}, err
		}
	}

	var execErr error
	allocs := testing.AllocsPerRun(100, func() {
		if err := ctx.Execute(args, ws); err != nil && execErr == nil {
			execErr = err
		}
	})
	if execErr != nil {
		return runReport{}, execErr
	}

	bnnsSamples := make([]time.Duration, iters)
	for i := range iters {
		t0 := time.Now()
		if err := ctx.Execute(args, ws); err != nil {
			return runReport{}, err
		}
		bnnsSamples[i] = time.Since(t0)
	}

	// Metal compute reference.
	mtl, err := newMetalMLP(x, w)
	if err != nil {
		return runReport{}, err
	}
	for range warmup {
		mtl.step()
	}
	metalSamples := make([]time.Duration, iters)
	for i := range iters {
		t0 := time.Now()
		mtl.step()
		metalSamples[i] = time.Since(t0)
	}
	metalOut := mtl.output()

	// Pure-Go float64 CPU reference.
	hBuf := make([]float64, hidden)
	refOut := make([]float32, dim)
	for range warmup {
		runReference(x, w, hBuf, refOut)
	}
	refSamples := make([]time.Duration, iters)
	for i := range iters {
		t0 := time.Now()
		runReference(x, w, hBuf, refOut)
		refSamples[i] = time.Since(t0)
	}

	return runReport{
		Dim:               dim,
		Hidden:            hidden,
		Iters:             iters,
		GraphBytes:        g.Size(),
		WorkspaceSize:     ctx.WorkspaceSize(),
		BNNSAllocsPerStep: allocs,
		BNNSLatency:       summarizeLatency(bnnsSamples),
		MetalLatency:      summarizeLatency(metalSamples),
		RefLatency:        summarizeLatency(refSamples),
		BNNSMaxAbsErr:     maxAbsDiff(bnnsOut, refOut),
		MetalMaxAbsErr:    maxAbsDiff(metalOut, refOut),
		ParityMaxDiff:     maxAbsDiff(bnnsOut, metalOut),
	}, nil
}

func main() {
	dim := flag.Int("dim", 256, "model hidden dimension")
	hidden := flag.Int("hidden", 1024, "FFN intermediate dimension")
	warmup := flag.Int("warmup", 20, "warmup iterations per backend")
	iters := flag.Int("iters", 500, "measured iterations per backend")
	singleThread := flag.Bool("single-thread", true, "compile BNNSGraph for single-thread execution")
	flag.Parse()

	rep, err := runBenchmark(*dim, *hidden, *warmup, *iters, *singleThread)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("BNNSGraph AMX Draft Block (batch=1, dim=%d, hidden=%d, iters=%d, single_thread=%v)\n",
		rep.Dim, rep.Hidden, rep.Iters, *singleThread)
	fmt.Printf("Compiled graph: %d bytes | Preallocated workspace: %d bytes | Allocs/step: %.2f\n\n",
		rep.GraphBytes, rep.WorkspaceSize, rep.BNNSAllocsPerStep)

	fmt.Printf("%-24s  %9s  %9s  %9s  %9s  %12s\n",
		"Backend", "Mean (µs)", "p50 (µs)", "p95 (µs)", "p99 (µs)", "MaxErr vs f64")
	fmt.Printf("%-24s  %9.2f  %9.2f  %9.2f  %9.2f  %12.3e\n",
		"BNNSGraph (AMX/CPU)", rep.BNNSLatency.MeanUS, rep.BNNSLatency.P50US, rep.BNNSLatency.P95US, rep.BNNSLatency.P99US, rep.BNNSMaxAbsErr)
	fmt.Printf("%-24s  %9.2f  %9.2f  %9.2f  %9.2f  %12.3e\n",
		"Metal Compute (GPU)", rep.MetalLatency.MeanUS, rep.MetalLatency.P50US, rep.MetalLatency.P95US, rep.MetalLatency.P99US, rep.MetalMaxAbsErr)
	fmt.Printf("%-24s  %9.2f  %9.2f  %9.2f  %9.2f  %12s\n",
		"Go Reference (fp64)", rep.RefLatency.MeanUS, rep.RefLatency.P50US, rep.RefLatency.P95US, rep.RefLatency.P99US, "0 (oracle)")

	fmt.Printf("\nBNNS vs Metal max abs diff: %.3e\n", rep.ParityMaxDiff)
	fmt.Printf("Speedup (BNNS p50 vs Metal p50): %.2fx\n", rep.MetalLatency.P50US/rep.BNNSLatency.P50US)
}
