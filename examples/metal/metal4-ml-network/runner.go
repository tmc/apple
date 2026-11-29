//go:build darwin

package main

import (
	"fmt"
	"math"
	"slices"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal4"
)

const mlpComputeShader = `
#include <metal_stdlib>
using namespace metal;

struct LinearParams {
    uint batch;
    uint inDim;
    uint outDim;
    uint applyRelu;
};

kernel void linear_layer(
    device const float        *x   [[buffer(0)]],
    device const float        *w   [[buffer(1)]],
    device const float        *b   [[buffer(2)]],
    device float              *y   [[buffer(3)]],
    constant LinearParams     &p   [[buffer(4)]],
    uint2 gid [[thread_position_in_grid]])
{
    uint o = gid.x;
    uint row = gid.y;
    if (o >= p.outDim || row >= p.batch) {
        return;
    }
    device const float *xRow = x + row * p.inDim;
    device const float *wRow = w + o * p.inDim;
    float acc = b[o];
    for (uint i = 0; i < p.inDim; ++i) {
        acc = fma(xRow[i], wRow[i], acc);
    }
    if (p.applyRelu != 0 && acc < 0.0f) {
        acc = 0.0f;
    }
    y[row * p.outDim + o] = acc;
}
`

type linearParams struct {
	batch     uint32
	inDim     uint32
	outDim    uint32
	applyRelu uint32
}

// StepStats summarizes per-step latency over N benchmark iterations.
type StepStats struct {
	Label                string
	EncodeMean           time.Duration
	Mean                 time.Duration
	P50                  time.Duration
	P95                  time.Duration
	P99                  time.Duration
	AllocatorBytesBefore uint64
	AllocatorBytesAfter  uint64
}

// MLNetworkRunner executes the compiled 2-layer MLP through Metal 4's native
// MTL4MachineLearningCommandEncoder and MTLTensor APIs.
type MLNetworkRunner struct {
	ctx       *metal4.CommandContext
	pipe      *metal4.MLPipeline
	inTensor  *metal4.Tensor
	outTensor *metal4.Tensor
	args      metal.MTL4ArgumentTable
	outLen    int
}

// NewMLNetworkRunner loads a compiled .mtlpackage, allocates resident input and
// output MTLTensors, and builds a reusable argument table.
func NewMLNetworkRunner(dev metal.MTLDevice, mtlpkgPath string, p MLPParams) (*MLNetworkRunner, error) {
	ctx, err := metal4.NewCommandContext(dev, metal4.Options{
		RingDepth:         metal4.DefaultRingDepth,
		ResidencyCapacity: 16,
		Label:             "ml-network",
	})
	if err != nil {
		return nil, err
	}

	pipe, err := ctx.NewMLPipelineFromURL(mtlpkgPath, metal4.MLPipelineOptions{
		Label: "mlp-2layer",
	})
	if err != nil {
		ctx.Close()
		return nil, err
	}

	cfg := p.Config
	inT, err := metal4.NewTensor(ctx, []int{cfg.Batch, cfg.In}, metal.MTLTensorDataTypeFloat32, metal4.TensorOptions{
		Label: "mlp-x",
	})
	if err != nil {
		pipe.Close()
		ctx.Close()
		return nil, err
	}
	if err := inT.WriteFloat32(p.X); err != nil {
		inT.Close()
		pipe.Close()
		ctx.Close()
		return nil, err
	}

	outT, err := metal4.NewTensor(ctx, []int{cfg.Batch, cfg.Out}, metal.MTLTensorDataTypeFloat32, metal4.TensorOptions{
		Label: "mlp-y",
	})
	if err != nil {
		inT.Close()
		pipe.Close()
		ctx.Close()
		return nil, err
	}

	args, err := pipe.NewArgumentTable("mlp-args", inT, outT)
	if err != nil {
		outT.Close()
		inT.Close()
		pipe.Close()
		ctx.Close()
		return nil, err
	}

	return &MLNetworkRunner{
		ctx:       ctx,
		pipe:      pipe,
		inTensor:  inT,
		outTensor: outT,
		args:      args,
		outLen:    cfg.Batch * cfg.Out,
	}, nil
}

// Bindings returns the reflected input/output tensor bindings of the ML pipeline.
func (r *MLNetworkRunner) Bindings() []metal4.MLBinding { return r.pipe.Bindings() }

// IntermediatesHeapSize returns the intermediates heap size reported by Metal.
func (r *MLNetworkRunner) IntermediatesHeapSize() uint { return r.pipe.IntermediatesHeapSize() }

// RunOnce executes a single synchronous ML inference and returns the output slice.
func (r *MLNetworkRunner) RunOnce() ([]float32, error) {
	if err := r.ctx.DispatchML(r.pipe, r.args, metal4.DefaultTimeout); err != nil {
		return nil, err
	}
	out := make([]float32, r.outLen)
	if err := r.outTensor.ReadFloat32(out); err != nil {
		return nil, err
	}
	return out, nil
}

// BenchmarkSync measures synchronous per-step latency (CommitAndWait each step).
func (r *MLNetworkRunner) BenchmarkSync(warmup, steps int) (StepStats, error) {
	for range warmup {
		slot, err := r.ctx.AcquireSlot(0, metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		if err := r.encodeStep(slot); err != nil {
			return StepStats{}, err
		}
		if err := r.ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
			return StepStats{}, err
		}
	}

	allocBefore := r.ctx.Pool().SlotAllocatedSize(0)
	latencies := make([]time.Duration, steps)
	var encodeTotal time.Duration

	for i := range steps {
		slot, err := r.ctx.AcquireSlot(0, metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		t0 := time.Now()
		if err := r.encodeStep(slot); err != nil {
			return StepStats{}, err
		}
		encodeTotal += time.Since(t0)
		if err := r.ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
			return StepStats{}, err
		}
		latencies[i] = time.Since(t0)
	}
	allocAfter := r.ctx.Pool().SlotAllocatedSize(0)

	st := computeStats("Metal 4 ML Encoder (sync)", latencies, encodeTotal)
	st.AllocatorBytesBefore = allocBefore
	st.AllocatorBytesAfter = allocAfter
	return st, nil
}

// BenchmarkPipelined measures triple-buffered pipelined throughput across the allocator ring.
func (r *MLNetworkRunner) BenchmarkPipelined(warmup, steps int) (StepStats, error) {
	for range warmup {
		slot, err := r.ctx.Acquire(metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		if err := r.encodeStep(slot); err != nil {
			return StepStats{}, err
		}
		if _, err := r.ctx.Commit(slot); err != nil {
			return StepStats{}, err
		}
	}
	if err := r.ctx.Drain(metal4.DefaultTimeout); err != nil {
		return StepStats{}, err
	}

	latencies := make([]time.Duration, steps)
	var encodeTotal time.Duration
	wallStart := time.Now()

	for i := range steps {
		t0 := time.Now()
		slot, err := r.ctx.Acquire(metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		tEnc := time.Now()
		if err := r.encodeStep(slot); err != nil {
			return StepStats{}, err
		}
		encodeTotal += time.Since(tEnc)
		if _, err := r.ctx.Commit(slot); err != nil {
			return StepStats{}, err
		}
		latencies[i] = time.Since(t0)
	}
	if err := r.ctx.Drain(metal4.DefaultTimeout); err != nil {
		return StepStats{}, err
	}
	wallTotal := time.Since(wallStart)

	st := computeStats("Metal 4 ML Encoder (ring=3)", latencies, encodeTotal)
	st.Mean = wallTotal / time.Duration(steps)
	return st, nil
}

func (r *MLNetworkRunner) encodeStep(slot *metal4.Slot) error {
	slot.Begin()
	enc, err := slot.NewMLEncoder()
	if err != nil {
		slot.End()
		return err
	}
	if err := enc.Dispatch(r.pipe, r.args); err != nil {
		enc.End()
		slot.End()
		return err
	}
	enc.End()
	slot.End()
	return nil
}

// Close releases tensors, ML pipeline, and command context residency.
func (r *MLNetworkRunner) Close() error {
	if r == nil {
		return nil
	}
	_ = r.outTensor.Close()
	_ = r.inTensor.Close()
	_ = r.pipe.Close()
	return r.ctx.Close()
}

// ComputeRunner executes the same 2-layer MLP via Metal 4 compute shaders as a
// GPU reference baseline.
type ComputeRunner struct {
	ctx    *metal4.CommandContext
	pso    metal.MTLComputePipelineState
	args1  metal.MTL4ArgumentTable
	args2  metal.MTL4ArgumentTable
	outBuf metal.MTLBuffer
	cfg    MLPConfig
}

// NewComputeRunner compiles the MSL linear_layer kernel and stages weight/activation buffers.
func NewComputeRunner(dev metal.MTLDevice, p MLPParams) (*ComputeRunner, error) {
	ctx, err := metal4.NewCommandContext(dev, metal4.Options{
		RingDepth:         metal4.DefaultRingDepth,
		ResidencyCapacity: 16,
		Label:             "ml-compute-ref",
	})
	if err != nil {
		return nil, err
	}

	lib, err := dev.NewLibraryWithSourceOptionsError(mlpComputeShader, nil)
	if err != nil {
		ctx.Close()
		return nil, fmt.Errorf("compile compute reference shader: %w", err)
	}
	pso, err := ctx.NewComputePipeline(lib, "linear_layer")
	if err != nil {
		ctx.Close()
		return nil, err
	}

	cfg := p.Config
	newFloatBuf := func(data []float32) metal.MTLBuffer {
		return dev.NewBufferWithBytesLengthOptions(unsafe.Pointer(&data[0]), uint(len(data)*4), metal.MTLResourceStorageModeShared)
	}
	xBuf := newFloatBuf(p.X)
	w1Buf := newFloatBuf(p.W1)
	b1Buf := newFloatBuf(p.B1)
	hBuf := dev.NewBufferWithLengthOptions(uint(cfg.Batch*cfg.Hidden*4), metal.MTLResourceStorageModeShared)
	w2Buf := newFloatBuf(p.W2)
	b2Buf := newFloatBuf(p.B2)
	yBuf := dev.NewBufferWithLengthOptions(uint(cfg.Batch*cfg.Out*4), metal.MTLResourceStorageModeShared)

	p1 := linearParams{batch: uint32(cfg.Batch), inDim: uint32(cfg.In), outDim: uint32(cfg.Hidden), applyRelu: 1}
	p2 := linearParams{batch: uint32(cfg.Batch), inDim: uint32(cfg.Hidden), outDim: uint32(cfg.Out), applyRelu: 0}
	p1Buf := dev.NewBufferWithBytesLengthOptions(unsafe.Pointer(&p1), uint(unsafe.Sizeof(p1)), metal.MTLResourceStorageModeShared)
	p2Buf := dev.NewBufferWithBytesLengthOptions(unsafe.Pointer(&p2), uint(unsafe.Sizeof(p2)), metal.MTLResourceStorageModeShared)

	if err := ctx.AddAllocations(xBuf, w1Buf, b1Buf, hBuf, w2Buf, b2Buf, yBuf, p1Buf, p2Buf); err != nil {
		ctx.Close()
		return nil, err
	}

	args1, err := ctx.NewArgumentTable("layer1", xBuf, w1Buf, b1Buf, hBuf, p1Buf)
	if err != nil {
		ctx.Close()
		return nil, err
	}
	args2, err := ctx.NewArgumentTable("layer2", hBuf, w2Buf, b2Buf, yBuf, p2Buf)
	if err != nil {
		ctx.Close()
		return nil, err
	}

	return &ComputeRunner{
		ctx:    ctx,
		pso:    pso,
		args1:  args1,
		args2:  args2,
		outBuf: yBuf,
		cfg:    cfg,
	}, nil
}

// RunOnce executes a single synchronous compute-shader MLP pass.
func (r *ComputeRunner) RunOnce() ([]float32, error) {
	slot, err := r.ctx.AcquireSlot(0, metal4.DefaultTimeout)
	if err != nil {
		return nil, err
	}
	r.encodeStep(slot)
	if err := r.ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
		return nil, err
	}
	n := r.cfg.Batch * r.cfg.Out
	out := make([]float32, n)
	copy(out, unsafe.Slice((*float32)(r.outBuf.Contents()), n))
	return out, nil
}

// BenchmarkSync measures synchronous per-step latency for the Metal 4 compute baseline.
func (r *ComputeRunner) BenchmarkSync(warmup, steps int) (StepStats, error) {
	for range warmup {
		slot, err := r.ctx.AcquireSlot(0, metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		r.encodeStep(slot)
		if err := r.ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
			return StepStats{}, err
		}
	}

	latencies := make([]time.Duration, steps)
	var encodeTotal time.Duration
	for i := range steps {
		slot, err := r.ctx.AcquireSlot(0, metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		t0 := time.Now()
		r.encodeStep(slot)
		encodeTotal += time.Since(t0)
		if err := r.ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
			return StepStats{}, err
		}
		latencies[i] = time.Since(t0)
	}
	return computeStats("Metal 4 Compute Ref (sync)", latencies, encodeTotal), nil
}

// BenchmarkPipelined measures triple-buffered pipelined throughput for the compute baseline.
func (r *ComputeRunner) BenchmarkPipelined(warmup, steps int) (StepStats, error) {
	for range warmup {
		slot, err := r.ctx.Acquire(metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		r.encodeStep(slot)
		if _, err := r.ctx.Commit(slot); err != nil {
			return StepStats{}, err
		}
	}
	if err := r.ctx.Drain(metal4.DefaultTimeout); err != nil {
		return StepStats{}, err
	}

	latencies := make([]time.Duration, steps)
	var encodeTotal time.Duration
	wallStart := time.Now()

	for i := range steps {
		t0 := time.Now()
		slot, err := r.ctx.Acquire(metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		tEnc := time.Now()
		r.encodeStep(slot)
		encodeTotal += time.Since(tEnc)
		if _, err := r.ctx.Commit(slot); err != nil {
			return StepStats{}, err
		}
		latencies[i] = time.Since(t0)
	}
	if err := r.ctx.Drain(metal4.DefaultTimeout); err != nil {
		return StepStats{}, err
	}
	wallTotal := time.Since(wallStart)

	st := computeStats("Metal 4 Compute Ref (ring=3)", latencies, encodeTotal)
	st.Mean = wallTotal / time.Duration(steps)
	return st, nil
}

func (r *ComputeRunner) encodeStep(slot *metal4.Slot) {
	slot.Begin()
	enc := slot.CommandBuffer.ComputeCommandEncoder()
	enc.SetComputePipelineState(r.pso)

	tg := metal.MTLSize{Width: 16, Height: 4, Depth: 1}
	enc.SetArgumentTable(r.args1)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(r.cfg.Hidden), Height: uint(r.cfg.Batch), Depth: 1},
		tg,
	)
	metal4.DispatchBarrier(enc)

	enc.SetArgumentTable(r.args2)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(r.cfg.Out), Height: uint(r.cfg.Batch), Depth: 1},
		tg,
	)
	enc.EndEncoding()
	slot.End()
}

// Close releases compute runner resources.
func (r *ComputeRunner) Close() error {
	if r == nil {
		return nil
	}
	return r.ctx.Close()
}

func computeStats(label string, samples []time.Duration, encodeTotal time.Duration) StepStats {
	sorted := slices.Clone(samples)
	slices.Sort(sorted)
	var sum time.Duration
	for _, d := range sorted {
		sum += d
	}
	n := len(sorted)
	pct := func(p float64) time.Duration {
		idx := int(math.Ceil(p*float64(n))) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= n {
			idx = n - 1
		}
		return sorted[idx]
	}
	return StepStats{
		Label:      label,
		EncodeMean: encodeTotal / time.Duration(n),
		Mean:       sum / time.Duration(n),
		P50:        pct(0.50),
		P95:        pct(0.95),
		P99:        pct(0.99),
	}
}

func compareSlices(a, b []float32) (maxAbs, rms float64) {
	var sqSum float64
	for i := range a {
		d := math.Abs(float64(a[i]) - float64(b[i]))
		if d > maxAbs {
			maxAbs = d
		}
		sqSum += d * d
	}
	rms = math.Sqrt(sqSum / float64(len(a)))
	return maxAbs, rms
}
