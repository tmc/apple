//go:build darwin

package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal4"
)

const tensorKernelsMSL = `
#include <metal_stdlib>
using namespace metal;

struct FillParams {
	uint count;
	uint rank;
};

kernel void fill_tensor(
	device float *out [[buffer(0)]],
	constant FillParams &params [[buffer(1)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= params.count) {
		return;
	}
	out[gid] = float(params.rank + 1) * 0.5f + float(gid & 1023u) * 0.0009765625f;
}

kernel void reduce_add(
	device const float *local_in  [[buffer(0)]],
	device const float *remote_in [[buffer(1)]],
	device float       *out       [[buffer(2)]],
	constant uint      &count     [[buffer(3)]],
	uint gid [[thread_position_in_grid]])
{
	if (gid >= count) {
		return;
	}
	out[gid] = local_in[gid] + remote_in[gid];
}
`

type fillParams struct {
	Count uint32
	Rank  uint32
}

// gpuRank holds one rank's Metal 4 compute context, resident float32 tensors,
// and compiled fill/reduce-add pipelines.
type gpuRank struct {
	caps      metal4.Capabilities
	mctx      *metal4.CommandContext
	fillPSO   metal.MTLComputePipelineState
	reducePSO metal.MTLComputePipelineState

	localTensor   *metal4.Tensor
	remoteTensor  *metal4.Tensor
	reducedTensor *metal4.Tensor

	fillParamsBuf metal.MTLBuffer
	countBuf      metal.MTLBuffer
	fillArgs      metal.MTL4ArgumentTable
	reduceArgs    metal.MTL4ArgumentTable

	numElems int
	rank     int
}

func newGPURank(rank int, numElems int) (*gpuRank, error) {
	if numElems <= 0 {
		return nil, fmt.Errorf("metal4: numElems must be > 0, got %d", numElems)
	}
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return nil, errors.New("metal4: no system default Metal device available")
	}
	caps := metal4.Probe(dev)
	if !caps.Ready() {
		return nil, fmt.Errorf("metal4: device %q is not Metal 4 ready (notes=%v)", caps.DeviceName, caps.Notes)
	}

	mctx, err := metal4.NewCommandContext(dev, metal4.Options{
		RingDepth:         2,
		ResidencyCapacity: 16,
		Label:             fmt.Sprintf("zctc-rank%d", rank),
	})
	if err != nil {
		return nil, fmt.Errorf("metal4: new command context: %w", err)
	}

	cleanup := true
	defer func() {
		if cleanup {
			_ = mctx.Close()
		}
	}()

	lib, err := dev.NewLibraryWithSourceOptionsError(tensorKernelsMSL, nil)
	if err != nil {
		return nil, fmt.Errorf("metal4: compile tensor shaders: %w", err)
	}
	fillPSO, err := mctx.NewComputePipeline(lib, "fill_tensor")
	if err != nil {
		return nil, fmt.Errorf("metal4: compile fill_tensor: %w", err)
	}
	reducePSO, err := mctx.NewComputePipeline(lib, "reduce_add")
	if err != nil {
		return nil, fmt.Errorf("metal4: compile reduce_add: %w", err)
	}

	newF32Tensor := func(label string) (*metal4.Tensor, error) {
		return metal4.NewTensor(mctx, []int{numElems}, metal.MTLTensorDataTypeFloat32, metal4.TensorOptions{
			Usage:        metal.MTLTensorUsageCompute,
			StorageMode:  metal.MTLStorageModeShared,
			BufferBacked: true,
			Label:        label,
		})
	}

	localT, err := newF32Tensor(fmt.Sprintf("rank%d-local", rank))
	if err != nil {
		return nil, err
	}
	remoteT, err := newF32Tensor(fmt.Sprintf("rank%d-remote", rank))
	if err != nil {
		_ = localT.Close()
		return nil, err
	}
	reducedT, err := newF32Tensor(fmt.Sprintf("rank%d-reduced", rank))
	if err != nil {
		_ = remoteT.Close()
		_ = localT.Close()
		return nil, err
	}

	fp := fillParams{Count: uint32(numElems), Rank: uint32(rank)}
	fillParamsBuf := dev.NewBufferWithBytesLengthOptions(unsafe.Pointer(&fp), uint(unsafe.Sizeof(fp)), metal.MTLResourceStorageModeShared)
	if fillParamsBuf == nil || fillParamsBuf.GetID() == 0 {
		return nil, errors.New("metal4: allocate fillParams buffer failed")
	}
	cnt := uint32(numElems)
	countBuf := dev.NewBufferWithBytesLengthOptions(unsafe.Pointer(&cnt), uint(unsafe.Sizeof(cnt)), metal.MTLResourceStorageModeShared)
	if countBuf == nil || countBuf.GetID() == 0 {
		return nil, errors.New("metal4: allocate count buffer failed")
	}

	if err := mctx.AddAllocations(fillParamsBuf, countBuf); err != nil {
		return nil, fmt.Errorf("metal4: add param allocations: %w", err)
	}

	fillArgs, err := mctx.NewArgumentTable(fmt.Sprintf("rank%d-fill-args", rank), localT.Buffer(), fillParamsBuf)
	if err != nil {
		return nil, err
	}
	reduceArgs, err := mctx.NewArgumentTable(
		fmt.Sprintf("rank%d-reduce-args", rank),
		localT.Buffer(),
		remoteT.Buffer(),
		reducedT.Buffer(),
		countBuf,
	)
	if err != nil {
		return nil, err
	}

	cleanup = false
	return &gpuRank{
		caps:          caps,
		mctx:          mctx,
		fillPSO:       fillPSO,
		reducePSO:     reducePSO,
		localTensor:   localT,
		remoteTensor:  remoteT,
		reducedTensor: reducedT,
		fillParamsBuf: fillParamsBuf,
		countBuf:      countBuf,
		fillArgs:      fillArgs,
		reduceArgs:    reduceArgs,
		numElems:      numElems,
		rank:          rank,
	}, nil
}

// Fill runs the Metal 4 fill_tensor compute kernel to populate this rank's
// local tensor slice on the GPU.
func (g *gpuRank) Fill() (time.Duration, error) {
	start := time.Now()
	slot, err := g.mctx.Acquire(metal4.DefaultTimeout)
	if err != nil {
		return 0, fmt.Errorf("metal4: acquire fill slot: %w", err)
	}
	slot.Begin()
	enc := slot.CommandBuffer.ComputeCommandEncoder()
	enc.SetComputePipelineState(g.fillPSO)
	enc.SetArgumentTable(g.fillArgs)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(g.numElems), Height: 1, Depth: 1},
		metal.MTLSize{Width: 256, Height: 1, Depth: 1},
	)
	metal4.DispatchBarrier(enc)
	enc.EndEncoding()
	slot.End()
	if err := g.mctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
		return 0, fmt.Errorf("metal4: commit fill: %w", err)
	}
	return time.Since(start), nil
}

// ReduceAdd runs the Metal 4 reduce_add compute kernel to sum localTensor and
// remoteTensor into reducedTensor on the GPU.
func (g *gpuRank) ReduceAdd() (time.Duration, error) {
	start := time.Now()
	slot, err := g.mctx.Acquire(metal4.DefaultTimeout)
	if err != nil {
		return 0, fmt.Errorf("metal4: acquire reduce slot: %w", err)
	}
	slot.Begin()
	enc := slot.CommandBuffer.ComputeCommandEncoder()
	enc.SetComputePipelineState(g.reducePSO)
	enc.SetArgumentTable(g.reduceArgs)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: uint(g.numElems), Height: 1, Depth: 1},
		metal.MTLSize{Width: 256, Height: 1, Depth: 1},
	)
	metal4.DispatchBarrier(enc)
	enc.EndEncoding()
	slot.End()
	if err := g.mctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
		return 0, fmt.Errorf("metal4: commit reduce_add: %w", err)
	}
	return time.Since(start), nil
}

// LocalBytes returns the zero-copy byte slice backing this rank's local tensor.
func (g *gpuRank) LocalBytes() []byte {
	return g.localTensor.Bytes()[:g.localTensor.ByteSize()]
}

// RemoteBytes returns the zero-copy byte slice backing this rank's remote tensor.
func (g *gpuRank) RemoteBytes() []byte {
	return g.remoteTensor.Bytes()[:g.remoteTensor.ByteSize()]
}

// ReducedBytes returns the zero-copy byte slice backing the GPU-reduced tensor.
func (g *gpuRank) ReducedBytes() []byte {
	return g.reducedTensor.Bytes()[:g.reducedTensor.ByteSize()]
}

// ReducedDigest returns the SHA-256 digest of the GPU-reduced tensor bytes.
func (g *gpuRank) ReducedDigest() [sha256.Size]byte {
	return sha256.Sum256(g.ReducedBytes())
}

// VerifyReducedExact checks every float32 element of the reduced tensor against
// the analytical sum of rank 0 + rank 1.
func (g *gpuRank) VerifyReducedExact() error {
	raw := g.ReducedBytes()
	for i := 0; i < g.numElems; i++ {
		gotBits := binary.LittleEndian.Uint32(raw[i*4 : i*4+4])
		got := math.Float32frombits(gotBits)
		r0 := float32(1)*0.5 + float32(i&1023)*0.0009765625
		r1 := float32(2)*0.5 + float32(i&1023)*0.0009765625
		want := r0 + r1
		if math.Float32bits(got) != math.Float32bits(want) {
			return fmt.Errorf("reduced[%d] = %g (0x%08x), want %g (0x%08x)",
				i, got, gotBits, want, math.Float32bits(want))
		}
	}
	return nil
}

func (g *gpuRank) Close() error {
	if g == nil {
		return nil
	}
	_ = g.reducedTensor.Close()
	_ = g.remoteTensor.Close()
	_ = g.localTensor.Close()
	return g.mctx.Close()
}
