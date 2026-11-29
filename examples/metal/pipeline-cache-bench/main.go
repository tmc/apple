//go:build darwin

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalcache"
)

const (
	numKernels   = 16
	defaultElems = 65536
)

type benchConfig struct {
	CacheDir string `json:"cache_dir"`
	Nonce    string `json:"nonce"`
	Elems    int    `json:"elems"`
	Metal4   bool   `json:"metal4"`
}

type reloadResult struct {
	Loaded          bool     `json:"loaded"`
	OpenDurationNS  int64    `json:"open_duration_ns"`
	LibDurationNS   int64    `json:"lib_duration_ns"`
	PipeDurationNS  int64    `json:"pipe_duration_ns"`
	TotalDurationNS int64    `json:"total_duration_ns"`
	OutputDigests   []string `json:"output_digests"`
}

type benchReport struct {
	GPUName               string
	OSBuild               string
	KeyShort              string
	Kernels               int
	Elems                 int
	ArchiveBytes          int64
	ColdLib               time.Duration
	ColdPipelines         time.Duration
	ColdSerialize         time.Duration
	ColdTotal             time.Duration
	WarmOpen              time.Duration
	WarmLib               time.Duration
	WarmPipelines         time.Duration
	WarmTotal             time.Duration
	PipelineSpeedup       float64
	TotalSpeedup          float64
	BitIdentical          bool
	MatchedKernels        int
	InvalidatedOnMutation bool
	StrictMissAfterMutate bool

	Metal4Supported       bool
	Metal4ArchiveBytes    int64
	Metal4ColdTotal       time.Duration
	Metal4ColdSerialize   time.Duration
	Metal4WarmOpen        time.Duration
	Metal4WarmPipelines   time.Duration
	Metal4WarmTotal       time.Duration
	Metal4PipelineSpeedup float64
	Metal4BitIdentical    bool
}

func main() {
	if os.Getenv("METALCACHE_BENCH_RELOAD") == "1" {
		if err := runReloadChildFromEnv(); err != nil {
			fmt.Fprintf(os.Stderr, "reload child: %v\n", err)
			os.Exit(1)
		}
		return
	}

	reloadOnly := flag.Bool("reload-only", false, "load existing archive from -cache-dir and print JSON metrics")
	cacheDir := flag.String("cache-dir", "", "cache directory (default: temporary directory under $TMPDIR)")
	nonce := flag.String("nonce", "", "source nonce to bypass Metal's system shader cache on cold compile")
	elems := flag.Int("elems", defaultElems, "number of float32 elements per kernel dispatch")
	useMetal4 := flag.Bool("metal4", false, "use Metal 4 archive path in -reload-only mode")
	flag.Parse()

	if *reloadOnly {
		res, err := runReload(benchConfig{
			CacheDir: *cacheDir,
			Nonce:    *nonce,
			Elems:    *elems,
			Metal4:   *useMetal4,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "reload: %v\n", err)
			os.Exit(1)
		}
		if err := json.NewEncoder(os.Stdout).Encode(res); err != nil {
			fmt.Fprintf(os.Stderr, "encode json: %v\n", err)
			os.Exit(1)
		}
		return
	}

	n := *nonce
	if n == "" {
		n = fmt.Sprintf("%d", time.Now().UnixNano())
	}

	report, err := runBenchmark(*cacheDir, n, *elems)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pipeline-cache-bench: %v\n", err)
		os.Exit(1)
	}
	printReport(report)
}

func runReloadChildFromEnv() error {
	raw := os.Getenv("METALCACHE_BENCH_CONFIG")
	if raw == "" {
		return errors.New("METALCACHE_BENCH_CONFIG is empty")
	}
	var cfg benchConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return fmt.Errorf("decode config: %w", err)
	}
	res, err := runReload(cfg)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(res)
}

// buildMSL generates 16 templated compute kernels (4 tile/unroll configs x 4 activations)
// with enough math and unrolled work to exercise Metal's backend compiler.
func buildMSL(nonce string, mutate bool) string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "// pipeline-cache-bench nonce=%s mutate=%v\n", nonce, mutate)
	b.WriteString(`#include <metal_stdlib>
using namespace metal;

template <int ACT>
static inline float apply_act(float x) {
    if (ACT == 0) {
        return max(x, 0.0f);
    } else if (ACT == 1) {
        // GELU approximation
        float x3 = x * x * x;
        return 0.5f * x * (1.0f + tanh(0.79788456f * (x + 0.044715f * x3)));
    } else if (ACT == 2) {
        // SiLU
        return x / (1.0f + exp(-x));
    } else {
        // Scaled tanh
        return tanh(0.5f * x) + 0.125f * x;
    }
}

template <int TILE, int ACT, int SALT>
static inline float eval_tiled(device const float *in, uint gid, uint count, float bias) {
    float acc = bias + float(SALT) * 0.0001f;
    #pragma unroll
    for (int t = 0; t < TILE; t++) {
        uint idx = (gid + uint(t) * 17u) % count;
        float v = in[idx];
        float a = apply_act<ACT>(v * 1.125f + float(t) * 0.0625f);
        float b = apply_act<ACT>(a * 0.875f - float(t) * 0.03125f);
        acc = fma(a, 0.65f, acc * 0.91f) + b * 0.25f;
    }
    return acc / float(TILE);
}
`)

	bias := "0.015625f"
	if mutate {
		bias = "0.031250f"
	}

	tiles := [4]int{1, 2, 4, 8}
	idx := 0
	for _, tile := range tiles {
		for act := 0; act < 4; act++ {
			fmt.Fprintf(&b, `
kernel void bench_k%02d(
    device const float *in [[buffer(0)]],
    device float *out [[buffer(1)]],
    constant uint &count [[buffer(2)]],
    uint gid [[thread_position_in_grid]]) {
    if (gid >= count) return;
    out[gid] = eval_tiled<%d, %d, %d>(in, gid, count, %s);
}
`, idx, tile, act, idx+1, bias)
			idx++
		}
	}
	return b.String()
}

func kernelName(i int) string {
	return fmt.Sprintf("bench_k%02d", i)
}

func makeInputData(n int) []float32 {
	in := make([]float32, n)
	for i := range in {
		x := float32((i%257)-128) * 0.03125
		in[i] = x + float32(math.Sin(float64(i)*0.01))*0.25
	}
	return in
}

func dispatchAndHash(dev metal.MTLDevice, psos []metal.MTLComputePipelineState, elems int) ([]string, error) {
	queue := dev.NewCommandQueue()
	if queue == nil || queue.GetID() == 0 {
		return nil, errors.New("create MTLCommandQueue failed")
	}
	defer objectivec.ObjectFromID(queue.GetID()).Release()

	byteLen := uint(elems * 4)
	inBuf := dev.NewBufferWithLengthOptions(byteLen, metal.MTLResourceStorageModeShared)
	outBuf := dev.NewBufferWithLengthOptions(byteLen, metal.MTLResourceStorageModeShared)
	countBuf := dev.NewBufferWithLengthOptions(4, metal.MTLResourceStorageModeShared)
	defer objectivec.ObjectFromID(inBuf.GetID()).Release()
	defer objectivec.ObjectFromID(outBuf.GetID()).Release()
	defer objectivec.ObjectFromID(countBuf.GetID()).Release()

	inSlice := unsafe.Slice((*float32)(inBuf.Contents()), elems)
	copy(inSlice, makeInputData(elems))
	*(*uint32)(countBuf.Contents()) = uint32(elems)

	outBytes := unsafe.Slice((*byte)(outBuf.Contents()), int(byteLen))
	digests := make([]string, len(psos))

	for i, pso := range psos {
		cb := queue.CommandBuffer()
		enc := cb.ComputeCommandEncoder()
		enc.SetComputePipelineState(pso)
		enc.SetBufferWithOffsetAtIndex(inBuf, 0, 0)
		enc.SetBufferWithOffsetAtIndex(outBuf, 0, 1)
		enc.SetBufferWithOffsetAtIndex(countBuf, 0, 2)

		tgWidth := pso.ThreadExecutionWidth()
		if tgWidth == 0 {
			tgWidth = 32
		}
		if maxTG := pso.MaxTotalThreadsPerThreadgroup(); tgWidth > maxTG && maxTG > 0 {
			tgWidth = maxTG
		}
		grid := metal.MTLSize{Width: uint(elems), Height: 1, Depth: 1}
		tg := metal.MTLSize{Width: tgWidth, Height: 1, Depth: 1}
		enc.DispatchThreadsThreadsPerThreadgroup(grid, tg)
		enc.EndEncoding()

		cb.Commit()
		cb.WaitUntilCompleted()

		sum := sha256.Sum256(outBytes)
		digests[i] = hex.EncodeToString(sum[:])
	}
	return digests, nil
}

func runReload(cfg benchConfig) (reloadResult, error) {
	if cfg.CacheDir == "" {
		return reloadResult{}, errors.New("empty cache dir")
	}
	if cfg.Elems <= 0 {
		cfg.Elems = defaultElems
	}

	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return reloadResult{}, errors.New("no Metal device available")
	}

	msl := buildMSL(cfg.Nonce, false)
	key, err := metalcache.CacheKey(dev, msl, metalcache.KeyOptions{
		Label: "bench16",
		Constants: map[string]string{
			"kernels": fmt.Sprintf("%d", numKernels),
			"tiles":   "1,2,4,8",
			"acts":    "relu,gelu,silu,tanh",
		},
	})
	if err != nil {
		return reloadResult{}, err
	}

	if cfg.Metal4 {
		return runReloadMetal4(dev, cfg, msl, key)
	}

	totalStart := time.Now()
	openStart := time.Now()
	arch, err := metalcache.Open(dev, cfg.CacheDir, key)
	if err != nil {
		return reloadResult{}, fmt.Errorf("open archive: %w", err)
	}
	defer arch.Close()
	openDur := time.Since(openStart)

	libStart := time.Now()
	lib, err := dev.NewLibraryWithSourceOptionsError(msl, nil)
	if err != nil {
		return reloadResult{}, fmt.Errorf("compile library: %w", err)
	}
	defer objectivec.ObjectFromID(lib.GetID()).Release()
	libDur := time.Since(libStart)

	pipeStart := time.Now()
	psos := make([]metal.MTLComputePipelineState, 0, numKernels)
	defer func() {
		for _, pso := range psos {
			objectivec.ObjectFromID(pso.GetID()).Release()
		}
	}()

	for i := 0; i < numKernels; i++ {
		fn := lib.NewFunctionWithName(kernelName(i))
		if fn == nil || fn.GetID() == 0 {
			return reloadResult{}, fmt.Errorf("function %s not found", kernelName(i))
		}
		desc := metal.NewMTLComputePipelineDescriptor()
		desc.SetComputeFunction(fn)
		pso, err := arch.NewComputePipelineStrict(desc)
		desc.Release()
		objectivec.ObjectFromID(fn.GetID()).Release()
		if err != nil {
			return reloadResult{}, fmt.Errorf("strict load %s: %w", kernelName(i), err)
		}
		psos = append(psos, pso)
	}
	pipeDur := time.Since(pipeStart)
	totalDur := time.Since(totalStart)

	digests, err := dispatchAndHash(dev, psos, cfg.Elems)
	if err != nil {
		return reloadResult{}, err
	}

	return reloadResult{
		Loaded:          arch.Loaded(),
		OpenDurationNS:  openDur.Nanoseconds(),
		LibDurationNS:   libDur.Nanoseconds(),
		PipeDurationNS:  pipeDur.Nanoseconds(),
		TotalDurationNS: totalDur.Nanoseconds(),
		OutputDigests:   digests,
	}, nil
}

func runReloadMetal4(dev metal.MTLDevice, cfg benchConfig, msl string, key metalcache.Key) (reloadResult, error) {
	totalStart := time.Now()
	openStart := time.Now()
	arch, err := metalcache.OpenMetal4(dev, cfg.CacheDir, key)
	if err != nil {
		return reloadResult{}, fmt.Errorf("open Metal 4 archive: %w", err)
	}
	defer arch.Close()
	openDur := time.Since(openStart)

	libStart := time.Now()
	libDesc := metal.NewMTL4LibraryDescriptor()
	libDesc.SetSource(msl)
	lib, err := arch.Compiler().NewLibraryWithDescriptorError(libDesc)
	libDesc.Release()
	if err != nil {
		return reloadResult{}, fmt.Errorf("Metal 4 compile library: %w", err)
	}
	defer objectivec.ObjectFromID(lib.GetID()).Release()
	libDur := time.Since(libStart)

	pipeStart := time.Now()
	psos := make([]metal.MTLComputePipelineState, 0, numKernels)
	defer func() {
		for _, pso := range psos {
			objectivec.ObjectFromID(pso.GetID()).Release()
		}
	}()

	for i := 0; i < numKernels; i++ {
		fnDesc := metal.NewMTL4LibraryFunctionDescriptor()
		fnDesc.SetLibrary(lib)
		fnDesc.SetName(kernelName(i))

		pipeDesc := metal.NewMTL4ComputePipelineDescriptor()
		pipeDesc.SetComputeFunctionDescriptor(fnDesc)

		pso, err := arch.NewComputePipelineFromArchive(pipeDesc)
		pipeDesc.Release()
		fnDesc.Release()
		if err != nil {
			return reloadResult{}, fmt.Errorf("Metal 4 load %s: %w", kernelName(i), err)
		}
		psos = append(psos, pso)
	}
	pipeDur := time.Since(pipeStart)
	totalDur := time.Since(totalStart)

	digests, err := dispatchAndHash(dev, psos, cfg.Elems)
	if err != nil {
		return reloadResult{}, err
	}

	return reloadResult{
		Loaded:          arch.Loaded(),
		OpenDurationNS:  openDur.Nanoseconds(),
		LibDurationNS:   libDur.Nanoseconds(),
		PipeDurationNS:  pipeDur.Nanoseconds(),
		TotalDurationNS: totalDur.Nanoseconds(),
		OutputDigests:   digests,
	}, nil
}

func spawnReloadChild(cfg benchConfig) (reloadResult, error) {
	exe, err := os.Executable()
	if err != nil {
		return reloadResult{}, fmt.Errorf("resolve executable: %w", err)
	}
	rawCfg, err := json.Marshal(cfg)
	if err != nil {
		return reloadResult{}, err
	}

	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(),
		"METALCACHE_BENCH_RELOAD=1",
		"METALCACHE_BENCH_CONFIG="+string(rawCfg),
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return reloadResult{}, fmt.Errorf("child reload failed: %w (stderr: %s)", err, stderr.String())
	}

	var res reloadResult
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		return reloadResult{}, fmt.Errorf("parse child output: %w (stdout: %q)", err, stdout.String())
	}
	return res, nil
}

func runBenchmark(cacheDir, nonce string, elems int) (benchReport, error) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return benchReport{}, errors.New("no Metal device available")
	}

	if cacheDir == "" {
		tmpDir, err := os.MkdirTemp("", "metalcache-bench-*")
		if err != nil {
			return benchReport{}, err
		}
		defer os.RemoveAll(tmpDir)
		cacheDir = tmpDir
	}

	msl := buildMSL(nonce, false)
	keyOpts := metalcache.KeyOptions{
		Label: "bench16",
		Constants: map[string]string{
			"kernels": fmt.Sprintf("%d", numKernels),
			"tiles":   "1,2,4,8",
			"acts":    "relu,gelu,silu,tanh",
		},
	}
	key, err := metalcache.CacheKey(dev, msl, keyOpts)
	if err != nil {
		return benchReport{}, err
	}

	// 1. Cold compile + populate MTLBinaryArchive + serialize.
	coldStart := time.Now()
	arch, err := metalcache.Open(dev, cacheDir, key)
	if err != nil {
		return benchReport{}, err
	}

	libStart := time.Now()
	lib, err := dev.NewLibraryWithSourceOptionsError(msl, nil)
	if err != nil {
		arch.Close()
		return benchReport{}, fmt.Errorf("compile library: %w", err)
	}
	coldLib := time.Since(libStart)

	pipeStart := time.Now()
	coldPSOs := make([]metal.MTLComputePipelineState, 0, numKernels)
	for i := 0; i < numKernels; i++ {
		fn := lib.NewFunctionWithName(kernelName(i))
		if fn == nil || fn.GetID() == 0 {
			arch.Close()
			objectivec.ObjectFromID(lib.GetID()).Release()
			return benchReport{}, fmt.Errorf("function %s not found", kernelName(i))
		}
		desc := metal.NewMTLComputePipelineDescriptor()
		desc.SetComputeFunction(fn)
		if err := arch.AddComputePipeline(desc); err != nil {
			desc.Release()
			objectivec.ObjectFromID(fn.GetID()).Release()
			arch.Close()
			objectivec.ObjectFromID(lib.GetID()).Release()
			return benchReport{}, fmt.Errorf("add %s: %w", kernelName(i), err)
		}
		pso, err := arch.NewComputePipelineStrict(desc)
		desc.Release()
		objectivec.ObjectFromID(fn.GetID()).Release()
		if err != nil {
			arch.Close()
			objectivec.ObjectFromID(lib.GetID()).Release()
			return benchReport{}, fmt.Errorf("cold pipeline %s: %w", kernelName(i), err)
		}
		coldPSOs = append(coldPSOs, pso)
	}
	coldPipes := time.Since(pipeStart)

	serStart := time.Now()
	if err := arch.Serialize(); err != nil {
		arch.Close()
		objectivec.ObjectFromID(lib.GetID()).Release()
		return benchReport{}, err
	}
	coldSer := time.Since(serStart)
	coldTotal := time.Since(coldStart)

	var archiveBytes int64
	if fi, err := os.Stat(arch.Path()); err == nil {
		archiveBytes = fi.Size()
	}

	coldDigests, err := dispatchAndHash(dev, coldPSOs, elems)
	for _, pso := range coldPSOs {
		objectivec.ObjectFromID(pso.GetID()).Release()
	}
	arch.Close()
	if err != nil {
		objectivec.ObjectFromID(lib.GetID()).Release()
		return benchReport{}, err
	}

	// 2. Reload in a fresh child process (Metal's in-process cache is cold).
	warmRes, err := spawnReloadChild(benchConfig{
		CacheDir: cacheDir,
		Nonce:    nonce,
		Elems:    elems,
	})
	if err != nil {
		objectivec.ObjectFromID(lib.GetID()).Release()
		return benchReport{}, err
	}
	if !warmRes.Loaded {
		objectivec.ObjectFromID(lib.GetID()).Release()
		return benchReport{}, errors.New("child process did not load cached archive")
	}

	matched := 0
	for i := 0; i < numKernels && i < len(warmRes.OutputDigests); i++ {
		if coldDigests[i] == warmRes.OutputDigests[i] {
			matched++
		}
	}

	// 3. Verify automatic invalidation on MSL mutation.
	mutMSL := buildMSL(nonce, true)
	mutKey, err := metalcache.CacheKey(dev, mutMSL, keyOpts)
	if err != nil {
		objectivec.ObjectFromID(lib.GetID()).Release()
		return benchReport{}, err
	}
	mutArch, err := metalcache.Open(dev, cacheDir, mutKey)
	if err != nil {
		objectivec.ObjectFromID(lib.GetID()).Release()
		return benchReport{}, err
	}
	invalidatedOnMut := !mutArch.Loaded() && mutArch.Invalidated()
	fn0 := lib.NewFunctionWithName(kernelName(0))
	desc0 := metal.NewMTLComputePipelineDescriptor()
	desc0.SetComputeFunction(fn0)
	_, strictErr := mutArch.NewComputePipelineStrict(desc0)
	strictMiss := strictErr != nil
	desc0.Release()
	objectivec.ObjectFromID(fn0.GetID()).Release()
	mutArch.Close()
	objectivec.ObjectFromID(lib.GetID()).Release()

	warmOpen := time.Duration(warmRes.OpenDurationNS)
	warmLib := time.Duration(warmRes.LibDurationNS)
	warmPipes := time.Duration(warmRes.PipeDurationNS)
	warmTotal := time.Duration(warmRes.TotalDurationNS)

	report := benchReport{
		GPUName:               key.GPUName,
		OSBuild:               key.OSBuild,
		KeyShort:              key.Short(),
		Kernels:               numKernels,
		Elems:                 elems,
		ArchiveBytes:          archiveBytes,
		ColdLib:               coldLib,
		ColdPipelines:         coldPipes,
		ColdSerialize:         coldSer,
		ColdTotal:             coldTotal,
		WarmOpen:              warmOpen,
		WarmLib:               warmLib,
		WarmPipelines:         warmPipes,
		WarmTotal:             warmTotal,
		PipelineSpeedup:       float64(coldPipes) / float64(max(warmPipes, 1)),
		TotalSpeedup:          float64(coldTotal) / float64(max(warmTotal, 1)),
		BitIdentical:          matched == numKernels,
		MatchedKernels:        matched,
		InvalidatedOnMutation: invalidatedOnMut,
		StrictMissAfterMutate: strictMiss,
	}

	// 4. Metal 4 MTL4PipelineDataSetSerializer + MTL4Archive benchmark if supported.
	if metalcache.SupportsMetal4(dev) {
		report.Metal4Supported = true
		if err := runMetal4Bench(dev, cacheDir, nonce, msl, key, elems, coldDigests, &report); err != nil {
			return benchReport{}, err
		}
	}

	return report, nil
}

func runMetal4Bench(dev metal.MTLDevice, cacheDir, nonce, msl string, key metalcache.Key, elems int, refDigests []string, report *benchReport) error {
	coldStart := time.Now()
	m4, err := metalcache.OpenMetal4(dev, cacheDir, key)
	if err != nil {
		return err
	}

	libDesc := metal.NewMTL4LibraryDescriptor()
	libDesc.SetSource(msl)
	lib, err := m4.Compiler().NewLibraryWithDescriptorError(libDesc)
	libDesc.Release()
	if err != nil {
		m4.Close()
		return err
	}

	pipeStart := time.Now()
	for i := 0; i < numKernels; i++ {
		fnDesc := metal.NewMTL4LibraryFunctionDescriptor()
		fnDesc.SetLibrary(lib)
		fnDesc.SetName(kernelName(i))

		pipeDesc := metal.NewMTL4ComputePipelineDescriptor()
		pipeDesc.SetComputeFunctionDescriptor(fnDesc)

		pso, err := m4.NewComputePipeline(pipeDesc)
		pipeDesc.Release()
		fnDesc.Release()
		if err != nil {
			objectivec.ObjectFromID(lib.GetID()).Release()
			m4.Close()
			return err
		}
		objectivec.ObjectFromID(pso.GetID()).Release()
	}
	coldPipes := time.Since(pipeStart)

	serStart := time.Now()
	if err := m4.Serialize(); err != nil {
		objectivec.ObjectFromID(lib.GetID()).Release()
		m4.Close()
		return err
	}
	coldSer := time.Since(serStart)
	coldTotal := time.Since(coldStart)

	if fi, err := os.Stat(m4.Path()); err == nil {
		report.Metal4ArchiveBytes = fi.Size()
	}
	objectivec.ObjectFromID(lib.GetID()).Release()
	m4.Close()

	warmRes, err := spawnReloadChild(benchConfig{
		CacheDir: cacheDir,
		Nonce:    nonce,
		Elems:    elems,
		Metal4:   true,
	})
	if err != nil {
		return err
	}
	if !warmRes.Loaded {
		return errors.New("child process did not load Metal 4 archive")
	}

	matched := 0
	for i := 0; i < numKernels && i < len(warmRes.OutputDigests); i++ {
		if refDigests[i] == warmRes.OutputDigests[i] {
			matched++
		}
	}

	warmPipes := time.Duration(warmRes.PipeDurationNS)
	report.Metal4ColdTotal = coldTotal
	report.Metal4ColdSerialize = coldSer
	report.Metal4WarmOpen = time.Duration(warmRes.OpenDurationNS)
	report.Metal4WarmPipelines = warmPipes
	report.Metal4WarmTotal = time.Duration(warmRes.TotalDurationNS)
	report.Metal4PipelineSpeedup = float64(coldPipes) / float64(max(warmPipes, 1))
	report.Metal4BitIdentical = matched == numKernels
	return nil
}

func printReport(r benchReport) {
	fmt.Printf("Device:  %s\n", r.GPUName)
	fmt.Printf("macOS:   %s\n", r.OSBuild)
	fmt.Printf("Key:     %s (%d templated compute kernels, %d float32 elements)\n", r.KeyShort, r.Kernels, r.Elems)
	fmt.Println()
	fmt.Println("MTLBinaryArchive (cold compile vs. fresh-subprocess cached load):")
	fmt.Printf("  Archive size:        %d bytes (%.1f KiB)\n", r.ArchiveBytes, float64(r.ArchiveBytes)/1024.0)
	fmt.Printf("  Cold compile:        total=%v (lib=%v, 16x pipelines=%v, serialize=%v)\n",
		r.ColdTotal.Round(time.Microsecond),
		r.ColdLib.Round(time.Microsecond),
		r.ColdPipelines.Round(time.Microsecond),
		r.ColdSerialize.Round(time.Microsecond))
	fmt.Printf("  Warm subprocess:     total=%v (open=%v, lib=%v, 16x strict load=%v)\n",
		r.WarmTotal.Round(time.Microsecond),
		r.WarmOpen.Round(time.Microsecond),
		r.WarmLib.Round(time.Microsecond),
		r.WarmPipelines.Round(time.Microsecond))
	fmt.Printf("  Pipeline speedup:    %.2fx (total %.2fx)\n", r.PipelineSpeedup, r.TotalSpeedup)
	fmt.Printf("  Bit-identical GPU:   %v (%d/%d kernels)\n", r.BitIdentical, r.MatchedKernels, r.Kernels)
	fmt.Printf("  MSL mutation check:  invalidated=%v strict_miss=%v\n", r.InvalidatedOnMutation, r.StrictMissAfterMutate)

	if r.Metal4Supported {
		fmt.Println()
		fmt.Println("Metal 4 (MTL4PipelineDataSetSerializer + MTL4Archive):")
		fmt.Printf("  Archive size:        %d bytes (%.1f KiB)\n", r.Metal4ArchiveBytes, float64(r.Metal4ArchiveBytes)/1024.0)
		fmt.Printf("  Cold compile:        total=%v (serialize=%v)\n",
			r.Metal4ColdTotal.Round(time.Microsecond),
			r.Metal4ColdSerialize.Round(time.Microsecond))
		fmt.Printf("  Warm subprocess:     total=%v (open=%v, 16x archive load=%v)\n",
			r.Metal4WarmTotal.Round(time.Microsecond),
			r.Metal4WarmOpen.Round(time.Microsecond),
			r.Metal4WarmPipelines.Round(time.Microsecond))
		fmt.Printf("  Pipeline speedup:    %.2fx\n", r.Metal4PipelineSpeedup)
		fmt.Printf("  Bit-identical GPU:   %v\n", r.Metal4BitIdentical)
	}
}
