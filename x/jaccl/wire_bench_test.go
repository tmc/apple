//go:build darwin

package jaccl

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/daemon"
	"github.com/tmc/apple/x/unifiedtrace"
	"github.com/tmc/apple/x/workgroup"
)

type wireBenchSize struct {
	name   string
	bytes  int
	iters  int
	warmup int
}

var wireBenchSizes = []wireBenchSize{
	// Decode latency band
	{"4KiB", 4 << 10, 200, 10},
	{"8KiB", 8 << 10, 200, 10},
	{"16KiB", 16 << 10, 200, 10},
	{"64KiB", 64 << 10, 200, 10},
	{"256KiB", 256 << 10, 100, 10},
	// Prefill / training bandwidth band
	{"512KiB", 512 << 10, 50, 5},
	{"1MiB", 1 << 20, 50, 5},
	{"2MiB", 2 << 20, 50, 5},
	{"4MiB", 4 << 20, 30, 5},
	{"16MiB", 16 << 20, 15, 5},
	{"64MiB", 64 << 20, 8, 5},
}

type wireBenchDType struct {
	name  string
	dtype DType
}

var wireBenchDTypes = []wireBenchDType{
	{"float32", Float32},
	{"bfloat16", BFloat16},
	{"float16", Float16},
}

type wireBenchSummary struct {
	mean   time.Duration
	p10    time.Duration
	p50    time.Duration
	p95    time.Duration
	p99    time.Duration
	max    time.Duration
	busbw  float64 // GB/s (1e9 bytes/s) using 2*(R-1)/R * payload / p50
	allocs float64
}

func summarizeWireBench(samples []time.Duration, payloadBytes, ranks int, allocsPerOp float64) wireBenchSummary {
	if len(samples) == 0 {
		return wireBenchSummary{}
	}
	sorted := make([]time.Duration, len(samples))
	var totalNS int64
	for i, d := range samples {
		sorted[i] = d
		totalNS += d.Nanoseconds()
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	p10 := percentileDurationInt(sorted, 10)
	p50 := percentileDurationInt(sorted, 50)
	p95 := percentileDurationInt(sorted, 95)
	p99 := percentileDurationInt(sorted, 99)
	maxDur := sorted[len(sorted)-1]
	mean := time.Duration(totalNS / int64(len(samples)))
	var busbw float64
	if p50 > 0 && ranks >= 2 {
		algbw := float64(payloadBytes) / p50.Seconds()
		busbw = algbw * (2.0 * float64(ranks-1) / float64(ranks)) / 1e9
	}
	return wireBenchSummary{
		mean:   mean,
		p10:    p10,
		p50:    p50,
		p95:    p95,
		p99:    p99,
		max:    maxDur,
		busbw:  busbw,
		allocs: allocsPerOp,
	}
}

// percentileDurationInt implements the integer index estimator
// idx = min(N-1, (N * p) / 100), matching upstream_wire_bench.cpp.
func percentileDurationInt(sorted []time.Duration, p int) time.Duration {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	idx := (n * p) / 100
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	return sorted[idx]
}

func wireBenchOpName(op string) string {
	switch strings.ToLower(strings.TrimSpace(op)) {
	case "", "allsum":
		return "AllSum"
	case "allmax":
		return "AllMax"
	case "allmin":
		return "AllMin"
	case "allgather":
		return "AllGather"
	default:
		return "AllSum"
	}
}

func formatBenchstatLine(op, topo, dtype, sizeName string, ranks, procs, iters int, s wireBenchSummary) string {
	return fmt.Sprintf(
		"BenchmarkWire%s/topo=%s/dtype=%s/size=%s/ranks=%d-%d %d %d ns/op %d p50-ns/op %d p95-ns/op %d p99-ns/op %d max-ns/op %.3f busbw-GB/s %.2f allocs/op",
		wireBenchOpName(op),
		topo,
		dtype,
		sizeName,
		ranks,
		procs,
		iters,
		s.mean.Nanoseconds(),
		s.p50.Nanoseconds(),
		s.p95.Nanoseconds(),
		s.p99.Nanoseconds(),
		s.max.Nanoseconds(),
		s.busbw,
		s.allocs,
	)
}

func parseWireBenchSizes(raw string) ([]wireBenchSize, error) {
	if strings.TrimSpace(raw) == "" {
		return wireBenchSizes, nil
	}
	byName := make(map[string]wireBenchSize, len(wireBenchSizes))
	for _, sz := range wireBenchSizes {
		byName[strings.ToLower(sz.name)] = sz
	}
	var out []wireBenchSize
	for _, tok := range strings.Split(raw, ",") {
		key := strings.ToLower(strings.TrimSpace(tok))
		if key == "" {
			continue
		}
		sz, ok := byName[key]
		if !ok {
			return nil, fmt.Errorf("unknown JACCL_BENCH_SIZES entry %q", tok)
		}
		out = append(out, sz)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("JACCL_BENCH_SIZES produced empty set")
	}
	return out, nil
}

func parseWireBenchDTypes(raw string) ([]wireBenchDType, error) {
	if strings.TrimSpace(raw) == "" {
		return wireBenchDTypes, nil
	}
	byName := make(map[string]wireBenchDType, len(wireBenchDTypes))
	for _, dt := range wireBenchDTypes {
		byName[strings.ToLower(dt.name)] = dt
	}
	var out []wireBenchDType
	for _, tok := range strings.Split(raw, ",") {
		key := strings.ToLower(strings.TrimSpace(tok))
		if key == "" {
			continue
		}
		dt, ok := byName[key]
		if !ok {
			return nil, fmt.Errorf("unknown JACCL_BENCH_DTYPES entry %q", tok)
		}
		out = append(out, dt)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("JACCL_BENCH_DTYPES produced empty set")
	}
	return out, nil
}

func wireBenchTopo() string {
	if raw := strings.ToLower(strings.TrimSpace(os.Getenv("JACCL_BENCH_TOPO"))); raw != "" {
		if raw == "ring" {
			return "ring"
		}
		return "mesh"
	}
	if os.Getenv("JACCL_HARDWARE_RING") == "1" || os.Getenv("JACCL_RING") == "1" {
		return "ring"
	}
	return "mesh"
}

func wireBenchPositiveIntEnv(keys ...string) int {
	for _, k := range keys {
		raw := strings.TrimSpace(os.Getenv(k))
		if raw == "" {
			continue
		}
		n, err := strconv.Atoi(raw)
		if err == nil && n > 0 {
			return n
		}
	}
	return 0
}

func allocAlignedBytes(size, align int) []byte {
	if size == 0 {
		return nil
	}
	if align <= 1 {
		return make([]byte, size)
	}
	raw := make([]byte, size+align-1)
	addr := uintptr(unsafe.Pointer(&raw[0]))
	rem := int(addr % uintptr(align))
	off := 0
	if rem != 0 {
		off = align - rem
	}
	return raw[off : off+size : off+size]
}

// wireBenchPageSize is the Apple Silicon VM page size and the MR cache
// registration granule.
const wireBenchPageSize = 16 << 10

// allocWireBenchBuffer returns a size-byte buffer. With mmap set the buffer
// is an anonymous page-aligned mapping whose length is rounded up to whole
// pages, so ibv_reg_mr can register it directly through the MR cache when size
// is itself a page multiple. The returned func releases the buffer.
func allocWireBenchBuffer(size int, mmap bool) ([]byte, func(), error) {
	if !mmap || size == 0 {
		return allocAlignedBytes(size, 64), func() {}, nil
	}
	mapped := (size + wireBenchPageSize - 1) &^ (wireBenchPageSize - 1)
	raw, err := syscall.Mmap(-1, 0, mapped, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		return nil, nil, fmt.Errorf("mmap %d bytes: %w", mapped, err)
	}
	return raw[:size:size], func() { _ = syscall.Munmap(raw) }, nil
}

// wireBenchMRStats reports MR cache counters when the group's backend keeps
// them.
func wireBenchMRStats(g *Group) (mrCacheStats, bool) {
	r, ok := g.backend.(interface{ mrCacheStats() mrCacheStats })
	if !ok {
		return mrCacheStats{}, false
	}
	return r.mrCacheStats(), true
}

func fillWireBenchBuffer(buf []byte, dtype DType, val float32) {
	switch dtype {
	case Float32:
		bits := math.Float32bits(val)
		for i := 0; i+4 <= len(buf); i += 4 {
			binary.LittleEndian.PutUint32(buf[i:], bits)
		}
	case BFloat16:
		bits := float32ToBFloat16(val)
		for i := 0; i+2 <= len(buf); i += 2 {
			binary.LittleEndian.PutUint16(buf[i:], bits)
		}
	case Float16:
		bits := float32ToHalf(val)
		for i := 0; i+2 <= len(buf); i += 2 {
			binary.LittleEndian.PutUint16(buf[i:], bits)
		}
	}
}

func expectedWireBenchReduceVal(op string, dtype DType, ranks int) float32 {
	switch strings.ToLower(strings.TrimSpace(op)) {
	case "allmax":
		return float32(ranks) + 0.25
	case "allmin":
		return 1.25
	default: // allsum
		var acc float32
		for r := 0; r < ranks; r++ {
			v := float32(r+1) + 0.25
			switch dtype {
			case Float32:
				acc += v
			case BFloat16:
				acc = bfloat16ToFloat32(float32ToBFloat16(acc + bfloat16ToFloat32(float32ToBFloat16(v))))
			case Float16:
				acc = halfToFloat32(float32ToHalf(acc + halfToFloat32(float32ToHalf(v))))
			}
		}
		return acc
	}
}

func verifyWireBenchDst(op string, dst []byte, payloadBytes int, dtype DType, ranks int) error {
	if strings.EqualFold(strings.TrimSpace(op), "allgather") {
		for r := 0; r < ranks; r++ {
			seg := dst[r*payloadBytes : (r+1)*payloadBytes]
			if err := verifyWireBenchUniform(seg, dtype, float32(r+1)+0.25); err != nil {
				return fmt.Errorf("allgather rank %d: %w", r, err)
			}
		}
		return nil
	}
	want := expectedWireBenchReduceVal(op, dtype, ranks)
	return verifyWireBenchUniform(dst, dtype, want)
}

func verifyWireBenchUniform(buf []byte, dtype DType, want float32) error {
	switch dtype {
	case Float32:
		wantBits := math.Float32bits(want)
		for i := 0; i+4 <= len(buf); i += 4 {
			if got := binary.LittleEndian.Uint32(buf[i:]); got != wantBits {
				return fmt.Errorf("float32 mismatch at byte %d: got 0x%08x (%g), want 0x%08x (%g)",
					i, got, math.Float32frombits(got), wantBits, want)
			}
		}
	case BFloat16:
		wantBits := float32ToBFloat16(want)
		for i := 0; i+2 <= len(buf); i += 2 {
			if got := binary.LittleEndian.Uint16(buf[i:]); got != wantBits {
				return fmt.Errorf("bfloat16 mismatch at byte %d: got 0x%04x (%g), want 0x%04x (%g)",
					i, got, bfloat16ToFloat32(got), wantBits, want)
			}
		}
	case Float16:
		wantBits := float32ToHalf(want)
		for i := 0; i+2 <= len(buf); i += 2 {
			if got := binary.LittleEndian.Uint16(buf[i:]); got != wantBits {
				return fmt.Errorf("float16 mismatch at byte %d: got 0x%04x (%g), want 0x%04x (%g)",
					i, got, halfToFloat32(got), wantBits, want)
			}
		}
	default:
		return fmt.Errorf("unsupported dtype %v", dtype)
	}
	return nil
}

func runWireBenchCollective(ctx context.Context, g *Group, op string, dst, src []byte, dtype DType) error {
	switch strings.ToLower(strings.TrimSpace(op)) {
	case "", "allsum":
		return g.AllSum(ctx, dst, src, dtype)
	case "allmax":
		return g.AllMax(ctx, dst, src, dtype)
	case "allmin":
		return g.AllMin(ctx, dst, src, dtype)
	case "allgather":
		return g.AllGather(ctx, dst, src)
	default:
		return fmt.Errorf("unsupported JACCL_BENCH_OP %q", op)
	}
}

func openWireBenchGroup(ctx context.Context, topo string) (*Group, error) {
	if os.Getenv("JACCL_HARDWARE_COORDINATOR") != "" {
		rank, err := strconv.Atoi(os.Getenv("JACCL_HARDWARE_RANK"))
		if err != nil {
			return nil, fmt.Errorf("JACCL_HARDWARE_RANK: %w", err)
		}
		size := 2
		if raw := os.Getenv("JACCL_HARDWARE_SIZE"); raw != "" {
			if size, err = strconv.Atoi(raw); err != nil {
				return nil, fmt.Errorf("JACCL_HARDWARE_SIZE: %w", err)
			}
		}
		port := 1
		if raw := os.Getenv("JACCL_HARDWARE_PORT"); raw != "" {
			if port, err = strconv.Atoi(raw); err != nil {
				return nil, fmt.Errorf("JACCL_HARDWARE_PORT: %w", err)
			}
		}
		groupID := os.Getenv("JACCL_HARDWARE_GROUP")
		if groupID == "" {
			groupID = "jaccl-wire-bench"
		}
		t := Mesh(size)
		if topo == "ring" {
			t = Ring(size)
		}
		return Open(ctx, Config{
			Rank:        rank,
			Size:        size,
			GroupID:     groupID,
			Coordinator: os.Getenv("JACCL_HARDWARE_COORDINATOR"),
			Device:      os.Getenv("JACCL_HARDWARE_DEVICE"),
			Port:        uint8(port),
			Topology:    t,
		})
	}
	if topo == "ring" && os.Getenv("JACCL_RING") == "" {
		_ = os.Setenv("JACCL_RING", "1")
	}
	return OpenEnv(ctx)
}

// TestWireBench is the synchronized multi-rank hardware wire benchmark entry
// point gated by JACCL_WIRE_BENCH=1. Both ranks execute identical warmup,
// Barrier(), fixed iteration counts, and post-loop output verification across
// decode (4..256 KiB) and bandwidth (512 KiB..64 MiB) sizes × 3 dtypes,
// emitting benchstat-native stdout rows on rank 0.
//
// Optional zero-overhead profiling hooks (inactive unless set):
//   - JACCL_BENCH_MMAP=1 allocates src and dst as page-aligned anonymous mmap
//     buffers so they register directly in the MR cache; per-cell MR cache
//     hits, misses, evictions, and fallbacks are logged.
//   - JACCL_WIRE_CPUPROFILE=<dir>
//   - JACCL_WIRE_MEMPROFILE=<dir> (hard-fails if allocs/op > 0)
//   - JACCL_WIRE_UNIFIEDTRACE=<dir> (asserts STWCount==0, GCCycleCount==0, LockWaitCount==0)
func TestWireBench(t *testing.T) {
	if os.Getenv("JACCL_WIRE_BENCH") != "1" {
		t.Skip("UNMEASURED: set JACCL_WIRE_BENCH=1 for a live hardware wire benchmark run")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	op := strings.ToLower(strings.TrimSpace(os.Getenv("JACCL_BENCH_OP")))
	if op == "" {
		op = "allsum"
	}
	topo := wireBenchTopo()
	sizes, err := parseWireBenchSizes(os.Getenv("JACCL_BENCH_SIZES"))
	if err != nil {
		t.Fatal(err)
	}
	dtypes, err := parseWireBenchDTypes(os.Getenv("JACCL_BENCH_DTYPES"))
	if err != nil {
		t.Fatal(err)
	}
	iterOverride := wireBenchPositiveIntEnv("JACCL_BENCH_ITERS", "JACCL_WIRE_BENCH_ITERS")
	warmupOverride := wireBenchPositiveIntEnv("JACCL_BENCH_WARMUP")

	cpuProfileDir := strings.TrimSpace(os.Getenv("JACCL_WIRE_CPUPROFILE"))
	memProfileDir := strings.TrimSpace(os.Getenv("JACCL_WIRE_MEMPROFILE"))
	traceDir := strings.TrimSpace(os.Getenv("JACCL_WIRE_UNIFIEDTRACE"))
	for _, dir := range []string{cpuProfileDir, memProfileDir, traceDir} {
		if dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatalf("mkdir %s: %v", dir, err)
			}
		}
	}

	group, err := openWireBenchGroup(ctx, topo)
	if err != nil {
		t.Fatalf("open wire bench group: %v", err)
	}
	defer func() {
		if err := group.Close(); err != nil {
			t.Errorf("close wire bench group: %v", err)
		}
	}()

	procs := runtime.GOMAXPROCS(0)
	if group.Rank() == 0 {
		fmt.Printf("goos: %s\ngoarch: %s\npkg: github.com/tmc/apple/x/jaccl\n", runtime.GOOS, runtime.GOARCH)
	}

	if os.Getenv("JACCL_BENCH_LATENCY_CRITICAL") == "1" {
		guard, err := daemon.AcquireLatencyCritical("jaccl-wire-bench")
		if err != nil {
			t.Fatalf("AcquireLatencyCritical: %v", err)
		}
		defer func() { _ = guard.Close() }()
	}

	qosMode := strings.ToLower(strings.TrimSpace(os.Getenv("JACCL_BENCH_QOS")))
	var wg *workgroup.Group
	if qosMode == "workgroup" {
		var err error
		wg, err = workgroup.New("jaccl-wire-bench")
		if err != nil {
			t.Fatalf("workgroup.New: %v", err)
		}
		defer func() { _ = wg.Close() }()
	}

	runSweep := func(runCtx context.Context) error {
		return runWireBenchSweep(t, runCtx, group, op, topo, sizes, dtypes, iterOverride, warmupOverride, cpuProfileDir, memProfileDir, traceDir, procs)
	}
	var sweepErr error
	switch qosMode {
	case "", "default":
		sweepErr = runSweep(ctx)
	case "user_interactive":
		sweepErr = workgroup.RunPinned(ctx, workgroup.UserInteractive, nil, runSweep)
	case "workgroup":
		sweepErr = workgroup.RunPinned(ctx, workgroup.UserInteractive, wg, runSweep)
	default:
		t.Fatalf("unknown JACCL_BENCH_QOS %q (want default, user_interactive, or workgroup)", qosMode)
	}
	if sweepErr != nil {
		t.Fatal(sweepErr)
	}
}

func runWireBenchSweep(
	t *testing.T,
	ctx context.Context,
	group *Group,
	op, topo string,
	sizes []wireBenchSize,
	dtypes []wireBenchDType,
	iterOverride, warmupOverride int,
	cpuProfileDir, memProfileDir, traceDir string,
	procs int,
) error {
	useMmap := os.Getenv("JACCL_BENCH_MMAP") == "1"
	for _, dt := range dtypes {
		for _, sz := range sizes {
			func() {
				iters := sz.iters
				if iterOverride > 0 {
					iters = iterOverride
				}
				warmup := sz.warmup
				if warmupOverride > 0 {
					warmup = warmupOverride
				}

				dstBytes := sz.bytes
				if op == "allgather" {
					dstBytes = sz.bytes * group.Size()
				}
				src, freeSrc, err := allocWireBenchBuffer(sz.bytes, useMmap)
				if err != nil {
					t.Fatalf("%s/%s src: %v", dt.name, sz.name, err)
				}
				dst, freeDst, err := allocWireBenchBuffer(dstBytes, useMmap)
				if err != nil {
					freeSrc()
					t.Fatalf("%s/%s dst: %v", dt.name, sz.name, err)
				}
				fillWireBenchBuffer(src, dt.dtype, float32(group.Rank()+1)+0.25)
				// Touch dst pages before registering/timing so mmap pages are faulted in.
				for i := 0; i < len(dst); i += 4096 {
					dst[i] = 0
				}
				if useMmap {
					if err := group.RegisterBuffer(src); err != nil {
						freeDst()
						freeSrc()
						t.Fatalf("%s/%s register src: %v", dt.name, sz.name, err)
					}
					if err := group.RegisterBuffer(dst); err != nil {
						_ = group.UnregisterBuffer(src)
						freeDst()
						freeSrc()
						t.Fatalf("%s/%s register dst: %v", dt.name, sz.name, err)
					}
				}
				defer func() {
					if useMmap {
						_ = group.UnregisterBuffer(dst)
						_ = group.UnregisterBuffer(src)
					}
					freeDst()
					freeSrc()
				}()
				mrBefore, haveMR := wireBenchMRStats(group)
				if useMmap {
					// Synchronize peers after ibv_reg_mr so neither rank sends a UC
					// packet while its peer is still registering memory.
					if err := group.Barrier(ctx); err != nil {
						t.Fatalf("%s/%s post-register barrier: %v", dt.name, sz.name, err)
					}
				}

				// Warmup and pre-barrier stay strictly outside timing.
				for wi := range warmup {
					if err := runWireBenchCollective(ctx, group, op, dst, src, dt.dtype); err != nil {
						t.Fatalf("%s/%s warmup[%d] rank=%d: %v", dt.name, sz.name, wi, group.Rank(), err)
					}
				}
				if err := group.Barrier(ctx); err != nil {
					t.Fatalf("%s/%s pre-barrier: %v", dt.name, sz.name, err)
				}

				samples := make([]time.Duration, iters)

				// Pre-quiesce GC before reading MemStats so background runtime
				// activity does not introduce allocs/op noise.
				runtime.GC()

				var cpuFile *os.File
				if cpuProfileDir != "" {
					p := filepath.Join(cpuProfileDir, fmt.Sprintf("cpu_%s_%s_%s_rank%d.pprof", topo, dt.name, sz.name, group.Rank()))
					cpuFile, err = os.Create(p)
					if err != nil {
						t.Fatalf("create cpu profile %s: %v", p, err)
					}
					if err := pprof.StartCPUProfile(cpuFile); err != nil {
						_ = cpuFile.Close()
						t.Fatalf("start cpu profile %s: %v", p, err)
					}
				}

				var rec *unifiedtrace.Recorder
				if traceDir != "" {
					rec, err = unifiedtrace.NewRecorder(metal.MTLDeviceObject{}, nil)
					if err != nil {
						t.Fatalf("unifiedtrace.NewRecorder: %v", err)
					}
					if err := rec.Start(); err != nil {
						t.Fatalf("unifiedtrace.Start: %v", err)
					}
				}

				var msBefore, msAfter runtime.MemStats
				runtime.ReadMemStats(&msBefore)

				var spanSink *wireSpanSink
				if os.Getenv("JACCL_WIRE_SPANS") == "1" {
					spanSink = newWireSpanSink(iters)
					activeWireSpans = spanSink
				}

				gapUS := wireBenchPositiveIntEnv("JACCL_BENCH_GAP_US")
				if rec != nil {
					spanName := op + "_" + sz.name
					for i := 0; i < iters; i++ {
						if gapUS > 0 && i > 0 {
							time.Sleep(time.Duration(gapUS) * time.Microsecond)
						}
						sp := rec.BeginSignpost(spanName, nil)
						start := time.Now()
						err := runWireBenchCollective(ctx, group, op, dst, src, dt.dtype)
						samples[i] = time.Since(start)
						sp.End()
						if err != nil {
							activeWireSpans = nil
							t.Fatalf("%s/%s iter %d: %v", dt.name, sz.name, i, err)
						}
					}
				} else {
					for i := 0; i < iters; i++ {
						if gapUS > 0 && i > 0 {
							time.Sleep(time.Duration(gapUS) * time.Microsecond)
						}
						start := time.Now()
						if err := runWireBenchCollective(ctx, group, op, dst, src, dt.dtype); err != nil {
							activeWireSpans = nil
							t.Fatalf("%s/%s iter %d: %v", dt.name, sz.name, i, err)
						}
						samples[i] = time.Since(start)
					}
				}
				activeWireSpans = nil

				runtime.ReadMemStats(&msAfter)
				if spanSink != nil && group.Rank() == 0 {
					ss := spanSink.summarize()
					t.Logf("wire_spans op=%s dtype=%s size=%s n=%d post_recv_ns=%d stage_copy_ns=%d post_send_ns=%d poll_wait_ns=%d reduce_ns=%d sum_ns=%d",
						wireBenchOpName(op), dt.name, sz.name, ss.n, ss.postRecv, ss.stageCopy, ss.postSend, ss.pollWait, ss.reduce, ss.total)
				}

				if cpuFile != nil {
					pprof.StopCPUProfile()
					if err := cpuFile.Close(); err != nil {
						t.Errorf("close cpu profile: %v", err)
					}
				}

				if rec != nil {
					tl, err := rec.Stop()
					if err != nil {
						t.Fatalf("unifiedtrace.Stop: %v", err)
					}
					tp := filepath.Join(traceDir, fmt.Sprintf("trace_%s_%s_%s_rank%d.json", topo, dt.name, sz.name, group.Rank()))
					tf, err := os.Create(tp)
					if err != nil {
						t.Fatalf("create trace file %s: %v", tp, err)
					}
					if err := tl.WriteChromeTrace(tf); err != nil {
						_ = tf.Close()
						t.Fatalf("write chrome trace %s: %v", tp, err)
					}
					if err := tf.Close(); err != nil {
						t.Errorf("close trace file %s: %v", tp, err)
					}
					sum := tl.Summarize()
					t.Logf("unifiedtrace topo=%s dtype=%s size=%s rank=%d wall_ns=%d stw=%d gc=%d lock_wait=%d signposts=%d",
						topo, dt.name, sz.name, group.Rank(), sum.WallNS, sum.STWCount, sum.GCCycleCount, sum.LockWaitCount, sum.SignpostCount)
					if sum.STWCount != 0 || sum.GCCycleCount != 0 || sum.LockWaitCount != 0 {
						t.Errorf("%s/%s unifiedtrace runtime stall detected: STWCount=%d GCCycleCount=%d LockWaitCount=%d",
							dt.name, sz.name, sum.STWCount, sum.GCCycleCount, sum.LockWaitCount)
					}
				}

				if err := group.Barrier(ctx); err != nil {
					t.Fatalf("%s/%s post-barrier: %v", dt.name, sz.name, err)
				}

				// Verify dst values outside the timer so neither arm can measure a no-op or silent corruption.
				if err := verifyWireBenchDst(op, dst, sz.bytes, dt.dtype, group.Size()); err != nil {
					t.Fatalf("%s/%s verify dst: %v", dt.name, sz.name, err)
				}

				allocsPerOp := float64(msAfter.Mallocs-msBefore.Mallocs) / float64(iters)
				if memProfileDir != "" {
					runtime.GC()
					mp := filepath.Join(memProfileDir, fmt.Sprintf("mem_%s_%s_%s_rank%d.pprof", topo, dt.name, sz.name, group.Rank()))
					mf, err := os.Create(mp)
					if err != nil {
						t.Fatalf("create mem profile %s: %v", mp, err)
					}
					if err := pprof.WriteHeapProfile(mf); err != nil {
						_ = mf.Close()
						t.Fatalf("write heap profile %s: %v", mp, err)
					}
					if err := mf.Close(); err != nil {
						t.Errorf("close mem profile %s: %v", mp, err)
					}
					if allocsPerOp > 0 {
						t.Fatalf("%s/%s steady-state allocs/op = %.4f (want 0.00)", dt.name, sz.name, allocsPerOp)
					}
				}

				if haveMR {
					mrAfter, _ := wireBenchMRStats(group)
					t.Logf("wire_bench_mrcache op=%s dtype=%s rank=%d size=%s mmap=%t hits=%d misses=%d evictions=%d fallbacks=%d",
						wireBenchOpName(op), dt.name, group.Rank(), sz.name, useMmap,
						mrAfter.Hits-mrBefore.Hits, mrAfter.Misses-mrBefore.Misses,
						mrAfter.Evictions-mrBefore.Evictions, mrAfter.Fallbacks-mrBefore.Fallbacks)
				}

				summary := summarizeWireBench(samples, sz.bytes, group.Size(), allocsPerOp)
				if group.Rank() == 0 {
					fmt.Println(formatBenchstatLine(op, topo, dt.name, sz.name, group.Size(), procs, iters, summary))
				}
				t.Logf("wire_bench op=%s topo=%s dtype=%s rank=%d size=%d bytes=%s iters=%d mean_us=%.2f p50_us=%.2f p95_us=%.2f p99_us=%.2f max_us=%.2f busbw_GBs=%.3f allocs_op=%.2f",
					wireBenchOpName(op), topo, dt.name, group.Rank(), group.Size(), sz.name, iters,
					float64(summary.mean.Nanoseconds())/1e3,
					float64(summary.p50.Nanoseconds())/1e3,
					float64(summary.p95.Nanoseconds())/1e3,
					float64(summary.p99.Nanoseconds())/1e3,
					float64(summary.max.Nanoseconds())/1e3,
					summary.busbw,
					summary.allocs,
				)
			}()
		}
	}
	return nil
}

// BenchmarkWireAllSum is a standard testing.B entry point gated by
// JACCL_WIRE_BENCH=1. Launch both ranks with a fixed -benchtime (e.g.
// -benchtime=50x) so both ranks execute the exact same b.N iterations.
func BenchmarkWireAllSum(b *testing.B) {
	if os.Getenv("JACCL_WIRE_BENCH") != "1" {
		b.Skip("UNMEASURED: set JACCL_WIRE_BENCH=1 for live hardware wire benchmarks")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	topo := wireBenchTopo()
	sizes, err := parseWireBenchSizes(os.Getenv("JACCL_BENCH_SIZES"))
	if err != nil {
		b.Fatal(err)
	}
	dtypes, err := parseWireBenchDTypes(os.Getenv("JACCL_BENCH_DTYPES"))
	if err != nil {
		b.Fatal(err)
	}
	warmupOverride := wireBenchPositiveIntEnv("JACCL_BENCH_WARMUP")

	group, err := openWireBenchGroup(ctx, topo)
	if err != nil {
		b.Fatalf("open wire bench group: %v", err)
	}
	defer func() {
		if err := group.Close(); err != nil {
			b.Errorf("close wire bench group: %v", err)
		}
	}()

	for _, dt := range dtypes {
		for _, sz := range sizes {
			sub := fmt.Sprintf("topo=%s/dtype=%s/size=%s/ranks=%d", topo, dt.name, sz.name, group.Size())
			b.Run(sub, func(b *testing.B) {
				src := allocAlignedBytes(sz.bytes, 64)
				dst := allocAlignedBytes(sz.bytes, 64)
				fillWireBenchBuffer(src, dt.dtype, float32(group.Rank()+1)+0.25)

				warmup := sz.warmup
				if warmupOverride > 0 {
					warmup = warmupOverride
				}
				for range warmup {
					if err := group.AllSum(ctx, dst, src, dt.dtype); err != nil {
						b.Fatalf("warmup: %v", err)
					}
				}
				if err := group.Barrier(ctx); err != nil {
					b.Fatalf("pre-barrier: %v", err)
				}

				samples := make([]time.Duration, b.N)
				runtime.GC()
				b.SetBytes(int64(sz.bytes))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					start := time.Now()
					if err := group.AllSum(ctx, dst, src, dt.dtype); err != nil {
						b.Fatalf("AllSum: %v", err)
					}
					samples[i] = time.Since(start)
				}
				b.StopTimer()

				if err := group.Barrier(ctx); err != nil {
					b.Fatalf("post-barrier: %v", err)
				}
				if err := verifyWireBenchDst("allsum", dst, sz.bytes, dt.dtype, group.Size()); err != nil {
					b.Fatalf("verify dst: %v", err)
				}
				summary := summarizeWireBench(samples, sz.bytes, group.Size(), 0)
				b.ReportMetric(float64(summary.p50.Nanoseconds()), "p50-ns/op")
				b.ReportMetric(float64(summary.p95.Nanoseconds()), "p95-ns/op")
				b.ReportMetric(float64(summary.p99.Nanoseconds()), "p99-ns/op")
				b.ReportMetric(float64(summary.max.Nanoseconds()), "max-ns/op")
				b.ReportMetric(summary.busbw, "busbw-GB/s")
			})
		}
	}
}

func TestWireBenchStats(t *testing.T) {
	samples := []time.Duration{
		10 * time.Microsecond,
		5 * time.Microsecond,
		20 * time.Microsecond,
		15 * time.Microsecond,
		100 * time.Microsecond,
	}
	got := summarizeWireBench(samples, 1<<20, 2, 0)
	if got.mean != 30*time.Microsecond {
		t.Fatalf("mean = %v, want 30us", got.mean)
	}
	if got.p50 != 15*time.Microsecond {
		t.Fatalf("p50 = %v, want 15us", got.p50)
	}
	if got.p95 != 100*time.Microsecond || got.p99 != 100*time.Microsecond || got.max != 100*time.Microsecond {
		t.Fatalf("p95=%v p99=%v max=%v, want 100us", got.p95, got.p99, got.max)
	}
	// For 2 ranks, 2*(2-1)/2 = 1.0, so busbw = (1 MiB / 15 us) / 1e9.
	wantBusbw := float64(1<<20) / (15e-6) / 1e9
	if math.Abs(got.busbw-wantBusbw) > 1e-6 {
		t.Fatalf("busbw = %f, want %f", got.busbw, wantBusbw)
	}

	line := formatBenchstatLine("allsum", "mesh", "float32", "4KiB", 2, 16, 200, got)
	wantPrefix := "BenchmarkWireAllSum/topo=mesh/dtype=float32/size=4KiB/ranks=2-16 200 30000 ns/op 15000 p50-ns/op 100000 p95-ns/op 100000 p99-ns/op 100000 max-ns/op "
	if !strings.HasPrefix(line, wantPrefix) || !strings.HasSuffix(line, " busbw-GB/s 0.00 allocs/op") {
		t.Fatalf("unexpected benchstat line:\n got: %s\nwant prefix: %s", line, wantPrefix)
	}

	// Verify 11 sizes × 3 dtypes default matrix and env filtering.
	allSizes, err := parseWireBenchSizes("")
	if err != nil || len(allSizes) != 11 {
		t.Fatalf("default sizes len=%d err=%v, want 11", len(allSizes), err)
	}
	subSizes, err := parseWireBenchSizes("8KiB,2MiB")
	if err != nil || len(subSizes) != 2 || subSizes[0].bytes != 8<<10 || subSizes[1].bytes != 2<<20 {
		t.Fatalf("filtered sizes = %+v, err=%v", subSizes, err)
	}
	allDTypes, err := parseWireBenchDTypes("")
	if err != nil || len(allDTypes) != 3 {
		t.Fatalf("default dtypes len=%d err=%v, want 3", len(allDTypes), err)
	}

	// Verify 64-byte alignment and fill/verify parity for all 3 dtypes.
	for _, dt := range allDTypes {
		buf := allocAlignedBytes(4096, 64)
		if uintptr(unsafe.Pointer(&buf[0]))%64 != 0 {
			t.Fatalf("%s buffer not 64-byte aligned", dt.name)
		}
		fillWireBenchBuffer(buf, dt.dtype, 3.5)
		if err := verifyWireBenchDst("allsum", buf, len(buf), dt.dtype, 2); err != nil {
			t.Fatalf("%s verify failed: %v", dt.name, err)
		}
	}
}
