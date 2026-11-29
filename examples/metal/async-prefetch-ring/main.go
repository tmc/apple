//go:build darwin

// Command async-prefetch-ring demonstrates out-of-core SSD-to-GPU transformer
// layer streaming on Apple Silicon without cgo.
//
// It composes:
//   - x/compression and metal.MTLIOCreateCompressionContext to pack N synthetic
//     transformer layer shards into compressed .mtlio files in $TMPDIR
//   - x/metalio (OpenCompressedFile + async MTLIOCommandQueue) to prefetch
//     layer i+1 into slot (i+1)%2 while layer i computes
//   - x/metalheap (2-slot ping-pong placement heap + MTLResidencySet) to bound
//     GPU resident weight memory to 2 layers instead of all N layers
//   - MTLSharedEvent to synchronize IO completion of slot i+1 with Metal compute
//     of slot i without CPU stalls
//   - x/metalcounters to measure GPU compute time, inter-layer idle bubbles,
//     and compute-vs-IO overlap efficiency
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/compression"
	"github.com/tmc/apple/x/metalcounters"
	"github.com/tmc/apple/x/metalheap"
	"github.com/tmc/apple/x/metalio"
)

const layerKernelMSL = `
#include <metal_stdlib>
using namespace metal;

struct LayerParams {
    uint numWeights;   // number of FP16 (ushort) weights in this layer
    uint numThreads;   // total compute threads (activation state length)
    uint computeIters; // FMA/activation iterations per weight block
    uint layerIndex;   // layer ordinal for deterministic per-layer bias
};

// transformer_layer_step consumes every FP16 weight in the current layer shard
// and updates state[tid] deterministically. Each thread owns a disjoint strided
// subset of weights so serial and overlapped runs produce bit-identical output.
kernel void transformer_layer_step(
    device const ushort *weights [[buffer(0)]],
    device float *state [[buffer(1)]],
    constant LayerParams &p [[buffer(2)]],
    uint tid [[thread_position_in_grid]])
{
    if (tid >= p.numThreads) {
        return;
    }

    float acc = state[tid];
    float layerBias = 1e-4f * float(p.layerIndex + 1u);

    // Stride across the entire layer weight tensor so every weight participates.
    for (uint idx = tid; idx < p.numWeights; idx += p.numThreads) {
        float w = float(as_type<half>(weights[idx]));
        // Deterministic residual FMA + SiLU-like gating block.
        float v = fma(acc, 0.9995f, w * 0.015625f + layerBias);
        for (uint k = 0; k < p.computeIters; k++) {
            float sig = 1.0f / (1.0f + exp(-v));
            v = fma(v * sig, 0.25f, fma(w, 0.0078125f, acc * 0.75f));
        }
        acc = v;
    }

    // Clamp to a well-conditioned finite range across many layers.
    state[tid] = acc / (1.0f + fabs(acc) * 0.0625f);
}
`

type layerParams struct {
	numWeights   uint32
	numThreads   uint32
	computeIters uint32
	layerIndex   uint32
}

type config struct {
	Layers       int
	LayerMiB     int
	Codec        string
	ComputeIters int
	Threads      int
	Iters        int
	Warmup       int
	ChunkSize    uint
}

type modeSample struct {
	wall          time.Duration
	ioWall        time.Duration
	compWall      time.Duration
	gpuCompute    time.Duration
	gpuIdleGap    time.Duration
	gpuSpan       time.Duration
	outputCRC32   uint32
	outputBytes   []byte
	countersValid bool
}

type modeSummary struct {
	WallMedian       time.Duration
	WallMin          time.Duration
	WallMax          time.Duration
	IOWallMedian     time.Duration
	CompWallMedian   time.Duration
	GPUComputeMedian time.Duration
	GPUIdleGapMedian time.Duration
	GPUUtilPct       float64
	EffectiveGiBS    float64
	OutputCRC32      uint32
}

type ringReport struct {
	DeviceName    string
	UnifiedMemory bool
	Codec         string
	Layers        int
	LayerBytes    uint64
	TotalRawBytes uint64
	TotalDiskBytes uint64
	ChunkSize     uint64

	CompressionRatio     float64
	RawCodecRatio        float64
	CompressionRoundTrip bool

	AlignedLayerBytes     uint
	HeapBytes             uint
	HeapUsedBytes         uint
	HeapFreeBytes         uint
	HeapActiveBuffers     int
	PeakResidentHeapBytes uint64
	MemorySavingsRatio    float64
	ThirdSlotRejected     bool

	CountersEnabled bool
	Serial          modeSummary
	Overlapped      modeSummary
	OverlapSpeedup  float64
	OverlapEffPct   float64
	BitIdentical    bool
}

func resolveCodec(name string) (metal.MTLIOCompressionMethod, compression.Algorithm, string, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "lzfse":
		return metal.MTLIOCompressionMethodLZFSE, compression.LZFSE, "LZFSE", nil
	case "lz4":
		return metal.MTLIOCompressionMethodLZ4, compression.LZ4, "LZ4", nil
	default:
		return 0, 0, "", fmt.Errorf("unsupported codec %q (want lzfse or lz4)", name)
	}
}

func releaseObj(obj objectivec.IObject) {
	if obj != nil && obj.GetID() != 0 {
		objectivec.ObjectFromID(obj.GetID()).Release()
	}
}

func runRingDemo(ctx context.Context, cfg config) (*ringReport, error) {
	if cfg.Layers < 2 {
		return nil, fmt.Errorf("layers must be >= 2, got %d", cfg.Layers)
	}
	if cfg.LayerMiB <= 0 {
		return nil, fmt.Errorf("layer-mib must be > 0, got %d", cfg.LayerMiB)
	}
	if cfg.ComputeIters <= 0 {
		return nil, fmt.Errorf("compute-iters must be > 0, got %d", cfg.ComputeIters)
	}
	if cfg.Threads <= 0 {
		return nil, fmt.Errorf("threads must be > 0, got %d", cfg.Threads)
	}
	if cfg.Iters <= 0 {
		return nil, fmt.Errorf("iters must be > 0, got %d", cfg.Iters)
	}
	if cfg.Warmup < 0 {
		return nil, fmt.Errorf("warmup must be >= 0, got %d", cfg.Warmup)
	}

	mtlioMethod, compAlg, codecLabel, err := resolveCodec(cfg.Codec)
	if err != nil {
		return nil, err
	}

	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return nil, errors.New("no Metal device available")
	}

	dir, err := os.MkdirTemp("", "async-prefetch-ring-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	layerBytes := uint64(cfg.LayerMiB) << 20
	totalRawBytes := layerBytes * uint64(cfg.Layers)

	chunkSize := uintptr(cfg.ChunkSize)
	if chunkSize == 0 {
		chunkSize = metal.MTLIOCompressionContextDefaultChunkSize()
	}

	// Generate N synthetic quantized FP16 layer shards and pack each into a
	// compressed .mtlio file. Cross-check layer 0 with x/compression.Encode/Decode
	// to report raw codec ratio alongside chunked .mtlio ratio.
	layerPaths := make([]string, cfg.Layers)
	var totalDiskBytes uint64
	var rawCodecRatio float64
	var compRoundTrip bool

	for i := range cfg.Layers {
		rawLayer := generateLayerWeights(layerBytes, uint32(i))
		if i == 0 {
			encoded, err := compression.Encode(compAlg, rawLayer)
			if err != nil {
				return nil, fmt.Errorf("x/compression encode layer 0: %w", err)
			}
			decoded, err := compression.Decode(compAlg, encoded)
			if err != nil {
				return nil, fmt.Errorf("x/compression decode layer 0: %w", err)
			}
			compRoundTrip = bytes.Equal(decoded, rawLayer)
			if len(encoded) > 0 {
				rawCodecRatio = float64(len(rawLayer)) / float64(len(encoded))
			}
		}

		p := filepath.Join(dir, fmt.Sprintf("layer_%02d.%s.mtlio", i, strings.ToLower(codecLabel)))
		sz, err := packMTLIOFile(p, rawLayer, mtlioMethod, chunkSize)
		if err != nil {
			return nil, fmt.Errorf("pack layer %d: %w", i, err)
		}
		layerPaths[i] = p
		totalDiskBytes += sz
	}

	// Open all N compressed layer handles via x/metalio.
	files := make([]*metalio.File, cfg.Layers)
	defer func() {
		for _, f := range files {
			if f != nil {
				_ = f.Close()
			}
		}
	}()
	for i, p := range layerPaths {
		f, err := metalio.OpenCompressedFile(dev, p, mtlioMethod)
		if err != nil {
			return nil, fmt.Errorf("open layer %d: %w", i, err)
		}
		f.SetLabel(fmt.Sprintf("layer-%02d", i))
		files[i] = f
	}

	ioQueue, err := metalio.NewQueue(dev, metalio.Options{
		Priority:              metal.MTLIOPriorityHigh,
		Type:                  metal.MTLIOCommandQueueTypeConcurrent,
		MaxCommandBufferCount: uint(max(64, cfg.Layers*2)),
		Label:                 "async-prefetch-ring-io",
	})
	if err != nil {
		return nil, fmt.Errorf("create metalio queue: %w", err)
	}
	defer ioQueue.Close()

	// Allocate a 2-slot ping-pong placement heap sized strictly for 2 layers.
	sa := dev.HeapBufferSizeAndAlignWithLengthOptions(uint(layerBytes), metal.MTLResourceStorageModeShared)
	if sa.Align == 0 {
		sa.Align = 1
	}
	if sa.Size < uint(layerBytes) {
		sa.Size = alignUp(uint(layerBytes), sa.Align)
	}
	heapSize := sa.Size * 2

	heap, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        heapSize,
		Type:        metal.MTLHeapTypePlacement,
		StorageMode: metal.MTLStorageModeShared,
		Label:       "prefetch-ring-2slot-heap",
	})
	if err != nil {
		return nil, fmt.Errorf("create 2-slot placement heap: %w", err)
	}
	defer heap.Close()

	var slots [2]*metalheap.Buffer
	for s := range 2 {
		b, err := heap.AllocBuffer(uint(layerBytes))
		if err != nil {
			return nil, fmt.Errorf("alloc ring slot %d: %w", s, err)
		}
		slots[s] = b
	}
	defer func() {
		for _, b := range slots {
			if b != nil {
				_ = heap.Free(b)
			}
		}
	}()

	// Prove the placement heap strictly bounds resident weight slots to 2.
	thirdBuf, thirdErr := heap.AllocBuffer(uint(layerBytes))
	thirdSlotRejected := errors.Is(thirdErr, metalheap.ErrOutOfMemory)
	if thirdBuf != nil {
		_ = heap.Free(thirdBuf)
	}

	// Commit the 2-slot placement heap to an MTLResidencySet and attach it to
	// the compute command queue so Metal tracks bounded weight residency.
	residency, err := metalheap.NewResidency(dev, metalheap.ResidencyConfig{
		Label:           "prefetch-ring-residency",
		InitialCapacity: 2,
	})
	if err != nil {
		return nil, fmt.Errorf("create residency set: %w", err)
	}
	defer residency.Close()

	if err := residency.AddHeap(heap); err != nil {
		return nil, fmt.Errorf("residency add heap: %w", err)
	}
	if err := residency.Commit(); err != nil {
		return nil, fmt.Errorf("residency commit: %w", err)
	}
	if err := residency.RequestResidency(); err != nil {
		return nil, fmt.Errorf("residency request: %w", err)
	}
	peakResidentHeapBytes := residency.AllocatedSize()
	heapStats := heap.Stats()

	// Compile the synthetic transformer layer compute kernel.
	computeQueue := dev.NewCommandQueue()
	if computeQueue == nil || computeQueue.GetID() == 0 {
		return nil, errors.New("create Metal compute command queue failed")
	}
	defer releaseObj(computeQueue)
	computeQueue.SetLabel("async-prefetch-ring-compute")
	computeQueue.AddResidencySet(residency.MTLResidencySet())
	defer computeQueue.RemoveResidencySet(residency.MTLResidencySet())

	lib, err := dev.NewLibraryWithSourceOptionsError(layerKernelMSL, nil)
	if err != nil {
		return nil, fmt.Errorf("compile MSL library: %w", err)
	}
	defer releaseObj(lib)

	fn := lib.NewFunctionWithName("transformer_layer_step")
	if fn == nil || fn.GetID() == 0 {
		return nil, errors.New("kernel function transformer_layer_step not found")
	}
	pso, err := dev.NewComputePipelineStateWithFunctionError(fn)
	releaseObj(fn)
	if err != nil {
		return nil, fmt.Errorf("create compute pipeline state: %w", err)
	}
	defer releaseObj(pso)

	// Activation state buffer (shared, small: cfg.Threads * 4 bytes).
	stateBytes := uint(cfg.Threads * 4)
	stateBuf := dev.NewBufferWithLengthOptions(stateBytes, metal.MTLResourceStorageModeShared)
	if stateBuf == nil || stateBuf.GetID() == 0 {
		return nil, fmt.Errorf("allocate state buffer (%d bytes) failed", stateBytes)
	}
	defer releaseObj(stateBuf)
	stateFloats := unsafe.Slice((*float32)(stateBuf.Contents()), cfg.Threads)
	stateRaw := unsafe.Slice((*byte)(stateBuf.Contents()), stateBytes)

	initState := make([]float32, cfg.Threads)
	for i := range initState {
		initState[i] = float32((i%29)-14) * 0.03125
	}

	// Pre-populate per-layer parameter buffers.
	paramSize := uint(unsafe.Sizeof(layerParams{}))
	paramBufs := make([]metal.MTLBuffer, cfg.Layers)
	defer func() {
		for _, pb := range paramBufs {
			releaseObj(pb)
		}
	}()
	numWeights := uint32(layerBytes / 2)
	for i := range cfg.Layers {
		pb := dev.NewBufferWithLengthOptions(paramSize, metal.MTLResourceStorageModeShared)
		if pb == nil || pb.GetID() == 0 {
			return nil, fmt.Errorf("allocate param buffer %d failed", i)
		}
		*(*layerParams)(pb.Contents()) = layerParams{
			numWeights:   numWeights,
			numThreads:   uint32(cfg.Threads),
			computeIters: uint32(cfg.ComputeIters),
			layerIndex:   uint32(i),
		}
		paramBufs[i] = pb
	}

	// Optional hardware timestamp sampler via x/metalcounters.
	caps := metalcounters.Probe(dev)
	var sampler *metalcounters.Sampler
	if caps.Metal3SampleBuffer {
		sampler, err = metalcounters.NewSampler(dev, cfg.Layers*2)
		if err != nil {
			return nil, fmt.Errorf("create metalcounters sampler: %w", err)
		}
		defer sampler.Close()
	}

	// Shared events for lockstep IO <-> compute synchronization in the 2-slot ring.
	ioDoneEvent := dev.NewSharedEvent()
	if ioDoneEvent == nil || ioDoneEvent.GetID() == 0 {
		return nil, errors.New("create ioDone MTLSharedEvent failed")
	}
	defer releaseObj(ioDoneEvent)
	ioDoneEvent.SetLabel("prefetch-ring-io-done")

	computeDoneEvent := dev.NewSharedEvent()
	if computeDoneEvent == nil || computeDoneEvent.GetID() == 0 {
		return nil, errors.New("create computeDone MTLSharedEvent failed")
	}
	defer releaseObj(computeDoneEvent)
	computeDoneEvent.SetLabel("prefetch-ring-compute-done")

	var eventEpoch uint64

	tgWidth := uint(min(256, cfg.Threads))
	gridSize := metal.MTLSize{Width: uint(cfg.Threads), Height: 1, Depth: 1}
	tgSize := metal.MTLSize{Width: tgWidth, Height: 1, Depth: 1}

	encodeLayerCompute := func(compCB metal.MTLCommandBuffer, layerIdx int, slotBuf metal.MTLBuffer) error {
		passDesc := metal.NewMTLComputePassDescriptor()
		defer passDesc.Release()
		passDesc.SetDispatchType(metal.MTLDispatchTypeSerial)
		if sampler != nil {
			if err := sampler.AttachComputePass(passDesc, 2*layerIdx, 2*layerIdx+1); err != nil {
				return fmt.Errorf("attach counter pass layer %d: %w", layerIdx, err)
			}
		}
		enc := compCB.ComputeCommandEncoderWithDescriptor(passDesc)
		enc.SetComputePipelineState(pso)
		enc.SetBufferWithOffsetAtIndex(slotBuf, 0, 0)
		enc.SetBufferWithOffsetAtIndex(stateBuf, 0, 1)
		enc.SetBufferWithOffsetAtIndex(paramBufs[layerIdx], 0, 2)
		enc.DispatchThreadsThreadsPerThreadgroup(gridSize, tgSize)
		enc.EndEncoding()
		return nil
	}

	runSerial := func() (modeSample, error) {
		copy(stateFloats, initState)
		var cal metalcounters.Calibration
		if sampler != nil {
			cal = metalcounters.BeginCalibration(dev)
		}
		t0 := time.Now()
		var ioWall, compWall time.Duration
		for i := range cfg.Layers {
			slot := i % 2
			slotBuf := slots[slot].MTLBuffer()
			tIO := time.Now()
			if err := ioQueue.LoadBuffer(ctx, files[i], 0, slotBuf, 0, layerBytes); err != nil {
				return modeSample{}, fmt.Errorf("serial load layer %d: %w", i, err)
			}
			ioWall += time.Since(tIO)

			tComp := time.Now()
			compCB := computeQueue.CommandBuffer()
			if compCB == nil || compCB.GetID() == 0 {
				return modeSample{}, fmt.Errorf("serial command buffer layer %d nil", i)
			}
			if err := encodeLayerCompute(compCB, i, slotBuf); err != nil {
				return modeSample{}, err
			}
			compCB.Commit()
			compCB.WaitUntilCompleted()
			compWall += time.Since(tComp)
			if st := compCB.Status(); st != metal.MTLCommandBufferStatusCompleted {
				return modeSample{}, fmt.Errorf("serial compute layer %d status=%v", i, st)
			}
		}
		wall := time.Since(t0)
		sample := modeSample{
			wall:        wall,
			ioWall:      ioWall,
			compWall:    compWall,
			outputCRC32: crc32.ChecksumIEEE(stateRaw),
			outputBytes: slices.Clone(stateRaw),
		}
		if sampler != nil {
			cal.Finish(dev)
			gpuComp, gpuGap, gpuSpan, err := resolveLayerTimings(sampler, cal, cfg.Layers)
			if err != nil {
				return modeSample{}, fmt.Errorf("serial resolve counters: %w", err)
			}
			sample.gpuCompute = gpuComp
			sample.gpuIdleGap = gpuGap
			sample.gpuSpan = gpuSpan
			sample.countersValid = true
		}
		return sample, nil
	}

	runOverlapped := func() (modeSample, error) {
		copy(stateFloats, initState)
		base := eventEpoch
		eventEpoch += uint64(cfg.Layers) + 2

		rawIOQ := ioQueue.Raw()
		if rawIOQ == nil {
			return modeSample{}, errors.New("metalio queue closed")
		}

		ioCBs := make([]metal.MTLIOCommandBuffer, cfg.Layers)
		compCBs := make([]metal.MTLCommandBuffer, cfg.Layers)

		var cal metalcounters.Calibration
		if sampler != nil {
			cal = metalcounters.BeginCalibration(dev)
		}
		t0 := time.Now()

		// Pipeline all N layers across the 2-slot ping-pong ring:
		//   - IO for layer i loads into slot[i%2] once layer i-2 compute releases it,
		//     then signals ioDoneEvent = base + i + 1.
		//   - Compute for layer i waits on ioDoneEvent = base + i + 1, runs on
		//     slot[i%2], then signals computeDoneEvent = base + i + 1.
		for i := range cfg.Layers {
			slot := i % 2
			slotBuf := slots[slot].MTLBuffer()
			sigVal := base + uint64(i+1)

			ioCB := rawIOQ.CommandBuffer()
			if ioCB == nil || ioCB.GetID() == 0 {
				return modeSample{}, fmt.Errorf("overlapped io command buffer layer %d nil", i)
			}
			if i >= 1 {
				// Serialize IO command buffers one-at-a-time on the concurrent queue so
				// each layer gets full multi-core decompression bandwidth without
				// contending with the next layer's IO, while overlapping with GPU compute.
				ioCB.WaitForEventValue(ioDoneEvent, base+uint64(i))
			}
			if i >= 2 {
				// Wait until layer i-2 finishes computing on this ring slot before overwriting it.
				ioCB.WaitForEventValue(computeDoneEvent, base+uint64(i-1))
			}
			ioCB.LoadBufferOffsetSizeSourceHandleSourceHandleOffset(
				slotBuf,
				0,
				uint(layerBytes),
				files[i].Raw(),
				0,
			)
			ioCB.SignalEventValue(ioDoneEvent, sigVal)
			ioCB.Commit()
			ioCBs[i] = ioCB

			compCB := computeQueue.CommandBuffer()
			if compCB == nil || compCB.GetID() == 0 {
				return modeSample{}, fmt.Errorf("overlapped compute command buffer layer %d nil", i)
			}
			compCB.EncodeWaitForEventValue(ioDoneEvent, sigVal)
			if err := encodeLayerCompute(compCB, i, slotBuf); err != nil {
				return modeSample{}, err
			}
			compCB.EncodeSignalEventValue(computeDoneEvent, sigVal)
			compCB.Commit()
			compCBs[i] = compCB
		}

		finalSig := base + uint64(cfg.Layers)
		if !computeDoneEvent.WaitUntilSignaledValueTimeoutMS(finalSig, 30_000) {
			return modeSample{}, fmt.Errorf("overlapped ring timed out waiting for layer %d", cfg.Layers-1)
		}
		compCBs[cfg.Layers-1].WaitUntilCompleted()
		wall := time.Since(t0)

		for i, ioCB := range ioCBs {
			if st := ioCB.Status(); st != metal.MTLIOStatusComplete {
				return modeSample{}, fmt.Errorf("overlapped io layer %d status=%v", i, st)
			}
		}
		for i, compCB := range compCBs {
			if st := compCB.Status(); st != metal.MTLCommandBufferStatusCompleted {
				return modeSample{}, fmt.Errorf("overlapped compute layer %d status=%v", i, st)
			}
		}

		sample := modeSample{
			wall:        wall,
			outputCRC32: crc32.ChecksumIEEE(stateRaw),
			outputBytes: slices.Clone(stateRaw),
		}
		if sampler != nil {
			cal.Finish(dev)
			gpuComp, gpuGap, gpuSpan, err := resolveLayerTimings(sampler, cal, cfg.Layers)
			if err != nil {
				return modeSample{}, fmt.Errorf("overlapped resolve counters: %w", err)
			}
			sample.gpuCompute = gpuComp
			sample.gpuIdleGap = gpuGap
			sample.gpuSpan = gpuSpan
			sample.countersValid = true
		}
		return sample, nil
	}

	// Warmup both modes so page cache, pipelines, and driver state are steady.
	for range cfg.Warmup {
		if _, err := runSerial(); err != nil {
			return nil, fmt.Errorf("warmup serial: %w", err)
		}
		if _, err := runOverlapped(); err != nil {
			return nil, fmt.Errorf("warmup overlapped: %w", err)
		}
	}

	serialSamples := make([]modeSample, cfg.Iters)
	overlapSamples := make([]modeSample, cfg.Iters)
	bitIdentical := true

	for it := range cfg.Iters {
		s, err := runSerial()
		if err != nil {
			return nil, fmt.Errorf("serial iter %d: %w", it, err)
		}
		o, err := runOverlapped()
		if err != nil {
			return nil, fmt.Errorf("overlapped iter %d: %w", it, err)
		}
		if s.outputCRC32 != o.outputCRC32 || !bytes.Equal(s.outputBytes, o.outputBytes) {
			bitIdentical = false
		}
		serialSamples[it] = s
		overlapSamples[it] = o
	}

	serialSum := summarizeMode(serialSamples, totalRawBytes)
	overlapSum := summarizeMode(overlapSamples, totalRawBytes)

	var speedup float64
	if overlapSum.WallMedian > 0 {
		speedup = float64(serialSum.WallMedian) / float64(overlapSum.WallMedian)
	}

	// Compute overlap efficiency from the serial IO and Compute breakdown:
	//   Hidden  = (T_serial_io + T_serial_compute) - T_overlap_wall
	//   MaxHide = min(T_serial_io, T_serial_compute) * (N-1)/N
	// (the first layer's IO and last layer's compute cannot be hidden).
	var overlapEffPct float64
	if serialSum.IOWallMedian > 0 && serialSum.CompWallMedian > 0 {
		tIO := float64(serialSum.IOWallMedian)
		tComp := float64(serialSum.CompWallMedian)
		hidden := (tIO + tComp) - float64(overlapSum.WallMedian)
		maxHide := math.Min(tIO, tComp) * float64(cfg.Layers-1) / float64(cfg.Layers)
		if maxHide > 0 {
			overlapEffPct = math.Max(0, math.Min(100, (hidden/maxHide)*100))
		}
	}

	compRatio := 1.0
	if totalDiskBytes > 0 {
		compRatio = float64(totalRawBytes) / float64(totalDiskBytes)
	}
	memSavings := float64(totalRawBytes) / float64(heapSize)

	return &ringReport{
		DeviceName:            dev.Name(),
		UnifiedMemory:         dev.HasUnifiedMemory(),
		Codec:                 codecLabel,
		Layers:                cfg.Layers,
		LayerBytes:            layerBytes,
		TotalRawBytes:         totalRawBytes,
		TotalDiskBytes:        totalDiskBytes,
		ChunkSize:             uint64(chunkSize),
		CompressionRatio:      compRatio,
		RawCodecRatio:         rawCodecRatio,
		CompressionRoundTrip:  compRoundTrip,
		AlignedLayerBytes:     sa.Size,
		HeapBytes:             heap.Size(),
		HeapUsedBytes:         heapStats.UsedBytes,
		HeapFreeBytes:         heapStats.FreeBytes,
		HeapActiveBuffers:     heapStats.ActiveBuffers,
		PeakResidentHeapBytes: peakResidentHeapBytes,
		MemorySavingsRatio:    memSavings,
		ThirdSlotRejected:     thirdSlotRejected,
		CountersEnabled:       sampler != nil,
		Serial:                serialSum,
		Overlapped:            overlapSum,
		OverlapSpeedup:        speedup,
		OverlapEffPct:         overlapEffPct,
		BitIdentical:          bitIdentical,
	}, nil
}

func resolveLayerTimings(sampler *metalcounters.Sampler, cal metalcounters.Calibration, layers int) (gpuCompute, gpuIdleGap, gpuSpan time.Duration, err error) {
	nanos, err := sampler.ResolveRangeNanos(cal, 0, layers*2)
	if err != nil {
		return 0, 0, 0, err
	}
	var compNS, gapNS uint64
	for i := range layers {
		s, e := nanos[2*i], nanos[2*i+1]
		if e > s {
			compNS += e - s
		}
		if i > 0 {
			prevEnd := nanos[2*(i-1)+1]
			if s > prevEnd {
				gapNS += s - prevEnd
			}
		}
	}
	var spanNS uint64
	if layers > 0 && nanos[2*(layers-1)+1] > nanos[0] {
		spanNS = nanos[2*(layers-1)+1] - nanos[0]
	}
	return time.Duration(compNS), time.Duration(gapNS), time.Duration(spanNS), nil
}

func summarizeMode(samples []modeSample, totalRawBytes uint64) modeSummary {
	walls := make([]time.Duration, len(samples))
	ioWalls := make([]time.Duration, len(samples))
	compWalls := make([]time.Duration, len(samples))
	gpuComps := make([]time.Duration, len(samples))
	gpuGaps := make([]time.Duration, len(samples))
	for i, s := range samples {
		walls[i] = s.wall
		ioWalls[i] = s.ioWall
		compWalls[i] = s.compWall
		gpuComps[i] = s.gpuCompute
		gpuGaps[i] = s.gpuIdleGap
	}
	slices.Sort(walls)
	slices.Sort(ioWalls)
	slices.Sort(compWalls)
	slices.Sort(gpuComps)
	slices.Sort(gpuGaps)

	medWall := medianDuration(walls)
	medIO := medianDuration(ioWalls)
	medCompWall := medianDuration(compWalls)
	medComp := medianDuration(gpuComps)
	medGap := medianDuration(gpuGaps)

	var gibs float64
	if medWall > 0 {
		gibs = (float64(totalRawBytes) / float64(1<<30)) / medWall.Seconds()
	}
	var utilPct float64
	if medWall > 0 && medComp > 0 {
		utilPct = math.Min(100, (float64(medComp)/float64(medWall))*100)
	}

	var crc uint32
	if len(samples) > 0 {
		crc = samples[len(samples)-1].outputCRC32
	}

	return modeSummary{
		WallMedian:       medWall,
		WallMin:          walls[0],
		WallMax:          walls[len(walls)-1],
		IOWallMedian:     medIO,
		CompWallMedian:   medCompWall,
		GPUComputeMedian: medComp,
		GPUIdleGapMedian: medGap,
		GPUUtilPct:       utilPct,
		EffectiveGiBS:    gibs,
		OutputCRC32:      crc,
	}
}

func medianDuration(sorted []time.Duration) time.Duration {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}

func packMTLIOFile(path string, data []byte, method metal.MTLIOCompressionMethod, chunkSize uintptr) (uint64, error) {
	cctx := metal.MTLIOCreateCompressionContext(path, method, chunkSize)
	if cctx == nil {
		return 0, fmt.Errorf("MTLIOCreateCompressionContext(%q, %s) returned nil", path, method)
	}

	const appendStep = 4 << 20
	for off := 0; off < len(data); off += appendStep {
		end := min(off+appendStep, len(data))
		chunk := data[off:end]
		metal.MTLIOCompressionContextAppendData(cctx, unsafe.Pointer(unsafe.SliceData(chunk)), uintptr(len(chunk)))
	}
	runtime.KeepAlive(data)

	status := metal.MTLIOFlushAndDestroyCompressionContext(cctx)
	if status != metal.MTLIOCompressionStatusComplete {
		return 0, fmt.Errorf("MTLIOFlushAndDestroyCompressionContext(%q) status=%s", path, status)
	}

	fi, err := os.Stat(path)
	if err != nil {
		return 0, fmt.Errorf("stat %q: %w", path, err)
	}
	return uint64(fi.Size()), nil
}

// generateLayerWeights builds a deterministic synthetic quantized FP16 layer
// shard with clustered small exponents, 5-bit quantized mantissas, and ~25%
// zero sparsity, seeded uniquely per layer index.
func generateLayerWeights(totalBytes uint64, layerIdx uint32) []byte {
	data := make([]byte, totalBytes)
	numVals := int(totalBytes / 2)

	state := uint32(0x51a7f319) ^ (layerIdx+1)*0x9e3779b9
	if state == 0 {
		state = 0x13579bdf
	}
	for i := range numVals {
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5

		var h uint16
		if state&0x3 != 0 {
			sign := uint16((state >> 2) & 0x1)
			exp := uint16(11 + ((state >> 3) & 0x3))
			mant := uint16(((state >> 5) & 0x1f) << 5)
			h = (sign << 15) | (exp << 10) | mant
		}
		binary.LittleEndian.PutUint16(data[i*2:], h)
	}
	return data
}

func alignUp(v, align uint) uint {
	if align <= 1 {
		return v
	}
	rem := v % align
	if rem == 0 {
		return v
	}
	return v + (align - rem)
}

func main() {
	var cfg config
	flag.IntVar(&cfg.Layers, "layers", 16, "number of transformer layer shards to stream")
	flag.IntVar(&cfg.LayerMiB, "layer-mib", 8, "uncompressed size per layer shard in MiB")
	flag.StringVar(&cfg.Codec, "codec", "lzfse", "compression codec for .mtlio shards (lzfse or lz4)")
	flag.IntVar(&cfg.ComputeIters, "compute-iters", 256, "FMA/SiLU iterations per weight element in GPU kernel")
	flag.IntVar(&cfg.Threads, "threads", 32768, "GPU compute threads per layer (activation state length)")
	flag.IntVar(&cfg.Iters, "iters", 3, "measured iterations (median reported)")
	flag.IntVar(&cfg.Warmup, "warmup", 1, "warmup iterations")
	flag.UintVar(&cfg.ChunkSize, "chunk-size", 0, "MTLIO compression chunk size in bytes (0 = Metal default)")
	flag.Parse()

	rep, err := runRingDemo(context.Background(), cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "async-prefetch-ring: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("=== Out-of-Core SSD -> GPU Async Prefetch Ring ===\n")
	fmt.Printf("Device: %s (UnifiedMemory=%v)\n", rep.DeviceName, rep.UnifiedMemory)
	fmt.Printf("Model:  %d layers x %d MiB = %.2f MiB uncompressed (%s .mtlio, chunk=%d B)\n",
		rep.Layers, rep.LayerBytes/(1<<20), float64(rep.TotalRawBytes)/float64(1<<20), rep.Codec, rep.ChunkSize)
	fmt.Printf("Disk:   %.2f MiB compressed  (ratio=%.2fx, x/compression raw=%.2fx, roundtrip=%v)\n",
		float64(rep.TotalDiskBytes)/float64(1<<20), rep.CompressionRatio, rep.RawCodecRatio, rep.CompressionRoundTrip)
	fmt.Printf("Heap:   2-slot placement heap = %.2f MiB (%d bytes), MTLResidencySet = %d bytes\n",
		float64(rep.HeapBytes)/float64(1<<20), rep.HeapBytes, rep.PeakResidentHeapBytes)
	fmt.Printf("Bound:  resident=%.2f MiB vs model=%.2f MiB (%.1fx memory reduction, 3rd-slot OOM=%v)\n\n",
		float64(rep.PeakResidentHeapBytes)/float64(1<<20),
		float64(rep.TotalRawBytes)/float64(1<<20),
		rep.MemorySavingsRatio, rep.ThirdSlotRejected)

	fmt.Printf("%-24s %10s %10s %10s %9s %11s %10s\n",
		"Mode", "Wall (ms)", "GPU (ms)", "Gap (ms)", "GPU Util", "Eff. GiB/s", "CRC32")
	fmt.Printf("%-24s %10s %10s %10s %9s %11s %10s\n",
		"----", "---------", "--------", "--------", "--------", "----------", "-----")
	printRow := func(name string, m modeSummary) {
		fmt.Printf("%-24s %10.2f %10.2f %10.2f %8.1f%% %11.2f 0x%08x\n",
			name,
			float64(m.WallMedian.Microseconds())/1000.0,
			float64(m.GPUComputeMedian.Microseconds())/1000.0,
			float64(m.GPUIdleGapMedian.Microseconds())/1000.0,
			m.GPUUtilPct,
			m.EffectiveGiBS,
			m.OutputCRC32,
		)
	}
	printRow("serial load-then-compute", rep.Serial)
	printRow("overlapped prefetch ring", rep.Overlapped)

	fmt.Printf("\nSummary:\n")
	fmt.Printf("  Serial breakdown     : IO=%.2f ms, Compute=%.2f ms (GPU counters=%.2f ms)\n",
		float64(rep.Serial.IOWallMedian.Microseconds())/1000.0,
		float64(rep.Serial.CompWallMedian.Microseconds())/1000.0,
		float64(rep.Serial.GPUComputeMedian.Microseconds())/1000.0)
	fmt.Printf("  Overlap speedup      : %.2fx (%.2f ms -> %.2f ms)\n",
		rep.OverlapSpeedup,
		float64(rep.Serial.WallMedian.Microseconds())/1000.0,
		float64(rep.Overlapped.WallMedian.Microseconds())/1000.0)
	if rep.CountersEnabled {
		fmt.Printf("  Overlap efficiency   : %.1f%% (x/metalcounters GPU idle gap %.2f ms -> %.2f ms)\n",
			rep.OverlapEffPct,
			float64(rep.Serial.GPUIdleGapMedian.Microseconds())/1000.0,
			float64(rep.Overlapped.GPUIdleGapMedian.Microseconds())/1000.0)
	}
	fmt.Printf("  Peak resident heap   : %d bytes (%.2f MiB, activeSlots=%d)\n",
		rep.PeakResidentHeapBytes, float64(rep.PeakResidentHeapBytes)/float64(1<<20), rep.HeapActiveBuffers)
	fmt.Printf("  Output verification  : bit_identical=%v (serial=0x%08x overlap=0x%08x)\n",
		rep.BitIdentical, rep.Serial.OutputCRC32, rep.Overlapped.OutputCRC32)
}
