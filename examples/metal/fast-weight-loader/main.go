//go:build darwin

// Command fast-weight-loader benchmarks direct NVMe-to-MTLBuffer weight loading
// using x/metalio against POSIX os.ReadFile+copy and mmap+copy controls, verifies
// byte/CRC32 parity, and runs a Metal compute dot-product sanity check over the
// loaded weights.
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalio"
)

const dotKernelMSL = `
#include <metal_stdlib>
using namespace metal;

kernel void sum_squares_f32(
	device const float* weights [[buffer(0)]],
	device float* partials      [[buffer(1)]],
	constant uint& count        [[buffer(2)]],
	uint tid                    [[thread_position_in_grid]],
	uint lid                    [[thread_position_in_threadgroup]],
	uint gid                    [[threadgroup_position_in_grid]],
	uint tgSize                 [[threads_per_threadgroup]])
{
	threadgroup float shared[256];
	float acc = 0.0f;
	uint stride = 256 * 256;
	for (uint i = tid; i < count; i += stride) {
		float v = weights[i];
		acc += v * v;
	}
	shared[lid] = acc;
	threadgroup_barrier(mem_flags::mem_threadgroup);
	for (uint s = tgSize / 2; s > 0; s >>= 1) {
		if (lid < s) {
			shared[lid] += shared[lid + s];
		}
		threadgroup_barrier(mem_flags::mem_threadgroup);
	}
	if (lid == 0) {
		partials[gid] = shared[0];
	}
}
`

type tensorSpec struct {
	Name   string
	Offset uint64
	Size   uint64
}

type benchStats struct {
	Name       string
	Median     time.Duration
	Mean       time.Duration
	Min        time.Duration
	Max        time.Duration
	MedianGiBS float64
}

type runConfig struct {
	SizeMiB int
	Tensors int
	Iters   int
	Warmup  int
}

type runReport struct {
	DeviceName     string
	UnifiedMemory  bool
	FileSizeBytes  uint64
	TensorCount    int
	WantCRC32      uint32
	SingleCRC32    uint32
	BatchCRC32     uint32
	ReadFileCRC32  uint32
	MmapCRC32      uint32
	ExactParity    bool
	CPUDot         float64
	GPUDot         float64
	DotRelErr      float64
	Stats          []benchStats
}

func main() {
	sizeMiB := flag.Int("size-mib", 64, "synthetic weight file size in MiB")
	tensors := flag.Int("tensors", 16, "number of synthetic tensors in the weight file")
	iters := flag.Int("iters", 5, "measured iterations per load path")
	warmup := flag.Int("warmup", 1, "warmup iterations per load path")
	flag.Parse()

	report, err := runBenchmark(context.Background(), runConfig{
		SizeMiB: *sizeMiB,
		Tensors: *tensors,
		Iters:   *iters,
		Warmup:  *warmup,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "fast-weight-loader: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Device: %s (UnifiedMemory=%v)\n", report.DeviceName, report.UnifiedMemory)
	fmt.Printf("Weight file: %d MiB (%d bytes), %d tensors\n",
		report.FileSizeBytes/(1<<20), report.FileSizeBytes, report.TensorCount)
	fmt.Printf("Parity: exact=%v crc32=0x%08x (single=0x%08x batch=0x%08x readfile=0x%08x mmap=0x%08x)\n",
		report.ExactParity, report.WantCRC32, report.SingleCRC32, report.BatchCRC32,
		report.ReadFileCRC32, report.MmapCRC32)
	fmt.Printf("GPU compute sum-of-squares sanity: gpu=%.6f cpu=%.6f rel_err=%.3e\n\n",
		report.GPUDot, report.CPUDot, report.DotRelErr)

	fmt.Printf("%-26s %10s %10s %10s %11s\n", "Path", "Median", "Mean", "Min", "Median GiB/s")
	fmt.Printf("%-26s %10s %10s %10s %11s\n", "----", "------", "----", "---", "------------")
	for _, s := range report.Stats {
		fmt.Printf("%-26s %10s %10s %10s %11.2f\n",
			s.Name,
			s.Median.Round(time.Microsecond),
			s.Mean.Round(time.Microsecond),
			s.Min.Round(time.Microsecond),
			s.MedianGiBS,
		)
	}
}

func runBenchmark(ctx context.Context, cfg runConfig) (*runReport, error) {
	if cfg.SizeMiB <= 0 {
		return nil, fmt.Errorf("size-mib must be > 0, got %d", cfg.SizeMiB)
	}
	if cfg.Tensors <= 0 {
		return nil, fmt.Errorf("tensors must be > 0, got %d", cfg.Tensors)
	}
	if cfg.Iters <= 0 {
		return nil, fmt.Errorf("iters must be > 0, got %d", cfg.Iters)
	}
	if cfg.Warmup < 0 {
		return nil, fmt.Errorf("warmup must be >= 0, got %d", cfg.Warmup)
	}

	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return nil, fmt.Errorf("no Metal device available")
	}

	dir, err := os.MkdirTemp("", "fast-weight-loader-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	totalBytes := uint64(cfg.SizeMiB) << 20
	weightPath := filepath.Join(dir, "weights.bin")
	specs, wantBytes, wantCRC, cpuDot, err := generateWeightFile(weightPath, totalBytes, cfg.Tensors)
	if err != nil {
		return nil, err
	}

	q, err := metalio.NewQueue(dev, metalio.Options{
		Priority: metal.MTLIOPriorityHigh,
		Type:     metal.MTLIOCommandQueueTypeConcurrent,
		Label:    "fast-weight-loader",
	})
	if err != nil {
		return nil, fmt.Errorf("create metalio queue: %w", err)
	}
	defer q.Close()

	ioFile, err := metalio.OpenFile(dev, weightPath)
	if err != nil {
		return nil, fmt.Errorf("open metalio file: %w", err)
	}
	defer ioFile.Close()

	buf := dev.NewBufferWithLengthOptions(uint(totalBytes), metal.MTLResourceStorageModeShared)
	if buf == nil || buf.GetID() == 0 {
		return nil, fmt.Errorf("allocate %d-byte MTLBuffer failed", totalBytes)
	}
	defer objectivec.ObjectFromID(buf.GetID()).Release()
	bufSlice := unsafe.Slice((*byte)(buf.Contents()), totalBytes)

	batchReqs := make([]metalio.LoadRequest, len(specs))
	for i, sp := range specs {
		batchReqs[i] = metalio.LoadRequest{
			File:         ioFile,
			FileOffset:   sp.Offset,
			Buffer:       buf,
			BufferOffset: sp.Offset,
			Size:         sp.Size,
		}
	}

	measure := func(name string, fn func() error) (benchStats, uint32, bool, error) {
		for range cfg.Warmup {
			if err := fn(); err != nil {
				return benchStats{}, 0, false, fmt.Errorf("%s warmup: %w", name, err)
			}
		}
		clear(bufSlice)
		durs := make([]time.Duration, cfg.Iters)
		for i := range cfg.Iters {
			t0 := time.Now()
			if err := fn(); err != nil {
				return benchStats{}, 0, false, fmt.Errorf("%s iter %d: %w", name, i, err)
			}
			durs[i] = time.Since(t0)
		}
		gotCRC := crc32.ChecksumIEEE(bufSlice)
		exact := gotCRC == wantCRC && bytes.Equal(bufSlice, wantBytes)
		return summarize(name, totalBytes, durs), gotCRC, exact, nil
	}

	singleStats, singleCRC, singleExact, err := measure("metalio (single)", func() error {
		return q.LoadBuffer(ctx, ioFile, 0, buf, 0, totalBytes)
	})
	if err != nil {
		return nil, err
	}

	batchStats, batchCRC, batchExact, err := measure(fmt.Sprintf("metalio (batch %d)", len(specs)), func() error {
		return q.LoadBatch(ctx, batchReqs)
	})
	if err != nil {
		return nil, err
	}

	// Run Metal compute sum-of-squares sanity check directly on the metalio-loaded MTLBuffer.
	gpuDot, err := runComputeSumSquares(dev, buf, uint32(totalBytes/4))
	if err != nil {
		return nil, fmt.Errorf("compute sanity check: %w", err)
	}

	readFileStats, readFileCRC, readFileExact, err := measure("posix os.ReadFile+copy", func() error {
		data, err := os.ReadFile(weightPath)
		if err != nil {
			return err
		}
		if uint64(len(data)) != totalBytes {
			return fmt.Errorf("short read: got %d, want %d", len(data), totalBytes)
		}
		copy(bufSlice, data)
		return nil
	})
	if err != nil {
		return nil, err
	}

	mmapStats, mmapCRC, mmapExact, err := measure("posix mmap+copy", func() error {
		f, err := os.Open(weightPath)
		if err != nil {
			return err
		}
		defer f.Close()
		mapped, err := syscall.Mmap(int(f.Fd()), 0, int(totalBytes), syscall.PROT_READ, syscall.MAP_SHARED)
		if err != nil {
			return err
		}
		defer syscall.Munmap(mapped)
		copy(bufSlice, mapped)
		return nil
	})
	if err != nil {
		return nil, err
	}

	relErr := 0.0
	if cpuDot != 0 {
		relErr = math.Abs(gpuDot-cpuDot) / math.Abs(cpuDot)
	}

	return &runReport{
		DeviceName:    dev.Name(),
		UnifiedMemory: dev.HasUnifiedMemory(),
		FileSizeBytes: totalBytes,
		TensorCount:   len(specs),
		WantCRC32:     wantCRC,
		SingleCRC32:   singleCRC,
		BatchCRC32:    batchCRC,
		ReadFileCRC32: readFileCRC,
		MmapCRC32:     mmapCRC,
		ExactParity:   singleExact && batchExact && readFileExact && mmapExact,
		CPUDot:        cpuDot,
		GPUDot:        gpuDot,
		DotRelErr:     relErr,
		Stats:         []benchStats{singleStats, batchStats, readFileStats, mmapStats},
	}, nil
}

func generateWeightFile(path string, totalBytes uint64, numTensors int) ([]tensorSpec, []byte, uint32, float64, error) {
	if totalBytes%4 != 0 {
		return nil, nil, 0, 0, fmt.Errorf("totalBytes must be a multiple of 4, got %d", totalBytes)
	}
	data := make([]byte, totalBytes)
	numFloats := int(totalBytes / 4)
	floats := unsafe.Slice((*float32)(unsafe.Pointer(unsafe.SliceData(data))), numFloats)

	// Deterministic small float32 weights in [-0.5, 0.5] so float32 reduction stays well-conditioned.
	var state uint32 = 0x12345678
	var cpuDot float64
	for i := range numFloats {
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5
		v := float32(int32(state&0x3ff)-512) / 1024.0
		floats[i] = v
		cpuDot += float64(v) * float64(v)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return nil, nil, 0, 0, fmt.Errorf("write weight file: %w", err)
	}

	// Partition totalBytes into numTensors 4-byte-aligned tensor slices.
	specs := make([]tensorSpec, 0, numTensors)
	baseSize := (totalBytes / uint64(numTensors)) &^ 3
	var offset uint64
	for i := range numTensors {
		sz := baseSize
		if i == numTensors-1 {
			sz = totalBytes - offset
		}
		specs = append(specs, tensorSpec{
			Name:   fmt.Sprintf("layer.%02d.weight", i),
			Offset: offset,
			Size:   sz,
		})
		offset += sz
	}

	return specs, data, crc32.ChecksumIEEE(data), cpuDot, nil
}

func runComputeSumSquares(dev metal.MTLDevice, weightBuf metal.MTLBuffer, count uint32) (float64, error) {
	lib, err := dev.NewLibraryWithSourceOptionsError(dotKernelMSL, nil)
	if err != nil {
		return 0, fmt.Errorf("compile MSL: %w", err)
	}
	defer objectivec.ObjectFromID(lib.GetID()).Release()

	fn := lib.NewFunctionWithName("sum_squares_f32")
	if fn == nil || fn.GetID() == 0 {
		return 0, fmt.Errorf("MSL function sum_squares_f32 not found")
	}
	defer objectivec.ObjectFromID(fn.GetID()).Release()

	pso, err := dev.NewComputePipelineStateWithFunctionError(fn)
	if err != nil {
		return 0, fmt.Errorf("create compute pipeline: %w", err)
	}
	defer objectivec.ObjectFromID(pso.GetID()).Release()

	const (
		numGroups = 256
		tgSize    = 256
	)
	partialBuf := dev.NewBufferWithLengthOptions(numGroups*4, metal.MTLResourceStorageModeShared)
	if partialBuf == nil || partialBuf.GetID() == 0 {
		return 0, fmt.Errorf("allocate partial buffer failed")
	}
	defer objectivec.ObjectFromID(partialBuf.GetID()).Release()

	cq := dev.NewCommandQueue()
	if cq == nil || cq.GetID() == 0 {
		return 0, fmt.Errorf("create compute command queue failed")
	}
	defer objectivec.ObjectFromID(cq.GetID()).Release()

	cb := cq.CommandBuffer()
	if cb == nil || cb.GetID() == 0 {
		return 0, fmt.Errorf("create compute command buffer failed")
	}

	enc := cb.ComputeCommandEncoder()
	if enc == nil || enc.GetID() == 0 {
		return 0, fmt.Errorf("create compute encoder failed")
	}

	var countBytes [4]byte
	binary.LittleEndian.PutUint32(countBytes[:], count)

	enc.SetComputePipelineState(pso)
	enc.SetBufferWithOffsetAtIndex(weightBuf, 0, 0)
	enc.SetBufferWithOffsetAtIndex(partialBuf, 0, 1)
	enc.SetBytesLengthAtIndex(countBytes[:], 2)
	enc.DispatchThreadsThreadsPerThreadgroup(
		metal.MTLSize{Width: numGroups * tgSize, Height: 1, Depth: 1},
		metal.MTLSize{Width: tgSize, Height: 1, Depth: 1},
	)
	enc.EndEncoding()

	cb.Commit()
	cb.WaitUntilCompleted()
	if cb.Status() != metal.MTLCommandBufferStatusCompleted {
		return 0, fmt.Errorf("compute command buffer status=%v", cb.Status())
	}

	partials := unsafe.Slice((*float32)(partialBuf.Contents()), numGroups)
	var sum float64
	for _, p := range partials {
		sum += float64(p)
	}
	return sum, nil
}

func summarize(name string, totalBytes uint64, durs []time.Duration) benchStats {
	sorted := make([]time.Duration, len(durs))
	copy(sorted, durs)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	var sum time.Duration
	for _, d := range sorted {
		sum += d
	}
	med := sorted[len(sorted)/2]
	if len(sorted)%2 == 0 {
		med = (sorted[len(sorted)/2-1] + sorted[len(sorted)/2]) / 2
	}
	gib := float64(totalBytes) / float64(1<<30)
	var gibs float64
	if med > 0 {
		gibs = gib / med.Seconds()
	}
	return benchStats{
		Name:       name,
		Median:     med,
		Mean:       sum / time.Duration(len(sorted)),
		Min:        sorted[0],
		Max:        sorted[len(sorted)-1],
		MedianGiBS: gibs,
	}
}
