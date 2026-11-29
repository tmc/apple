//go:build darwin

// Command compressed-weight-stream benchmarks Metal compressed weight loading
// (.mtlio LZ4 and LZFSE via x/metalio.OpenCompressedFile) against uncompressed
// x/metalio and CPU x/compression.Decode + copy, verifying CRC32 and exact
// byte-for-byte parity.
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/compression"
	"github.com/tmc/apple/x/metalio"
)

type runConfig struct {
	SizeMiB   int
	Iters     int
	Warmup    int
	ChunkSize uint
}

type pathResult struct {
	Name       string
	DiskBytes  uint64
	Ratio      float64
	Median     time.Duration
	Mean       time.Duration
	Min        time.Duration
	Max        time.Duration
	MedianGiBS float64
	CRC32      uint32
	Exact      bool
}

type runReport struct {
	DeviceName    string
	UnifiedMemory bool
	RawBytes      uint64
	ChunkSize     uint64
	WantCRC32     uint32
	AllExact      bool
	Results       []pathResult
}

func main() {
	sizeMiB := flag.Int("size-mib", 64, "synthetic FP16-like weight tensor size in MiB")
	iters := flag.Int("iters", 5, "measured iterations per load path")
	warmup := flag.Int("warmup", 1, "warmup iterations per load path")
	chunkSize := flag.Uint("chunk-size", 0, "MTLIO compression chunk size in bytes (0 = Metal default)")
	flag.Parse()

	report, err := runBenchmark(context.Background(), runConfig{
		SizeMiB:   *sizeMiB,
		Iters:     *iters,
		Warmup:    *warmup,
		ChunkSize: *chunkSize,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "compressed-weight-stream: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Device: %s (UnifiedMemory=%v)\n", report.DeviceName, report.UnifiedMemory)
	fmt.Printf("Weight tensor: %d MiB (%d bytes), MTLIO chunk=%d bytes, want crc32=0x%08x\n",
		report.RawBytes/(1<<20), report.RawBytes, report.ChunkSize, report.WantCRC32)
	fmt.Printf("Parity: all_exact=%v\n\n", report.AllExact)

	fmt.Printf("%-30s %9s %7s %10s %10s %10s %11s %10s %5s\n",
		"Path", "Disk MiB", "Ratio", "Median", "Mean", "Min", "Eff. GiB/s", "CRC32", "Exact")
	fmt.Printf("%-30s %9s %7s %10s %10s %10s %11s %10s %5s\n",
		"----", "--------", "-----", "------", "----", "---", "----------", "-----", "-----")
	for _, r := range report.Results {
		fmt.Printf("%-30s %9.2f %6.2fx %10s %10s %10s %11.2f 0x%08x %5v\n",
			r.Name,
			float64(r.DiskBytes)/float64(1<<20),
			r.Ratio,
			r.Median.Round(time.Microsecond),
			r.Mean.Round(time.Microsecond),
			r.Min.Round(time.Microsecond),
			r.MedianGiBS,
			r.CRC32,
			r.Exact,
		)
	}
}

func runBenchmark(ctx context.Context, cfg runConfig) (*runReport, error) {
	if cfg.SizeMiB <= 0 {
		return nil, fmt.Errorf("size-mib must be > 0, got %d", cfg.SizeMiB)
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

	dir, err := os.MkdirTemp("", "compressed-weight-stream-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	totalBytes := uint64(cfg.SizeMiB) << 20
	rawData := generateQuantizedFP16Weights(totalBytes)
	wantCRC := crc32.ChecksumIEEE(rawData)

	rawPath := filepath.Join(dir, "weights.bin")
	if err := os.WriteFile(rawPath, rawData, 0o600); err != nil {
		return nil, fmt.Errorf("write raw weights: %w", err)
	}

	chunkSize := uintptr(cfg.ChunkSize)
	if chunkSize == 0 {
		chunkSize = metal.MTLIOCompressionContextDefaultChunkSize()
	}

	lz4MtlioPath := filepath.Join(dir, "weights.lz4.mtlio")
	lz4MtlioSize, err := packMTLIOFile(lz4MtlioPath, rawData, metal.MTLIOCompressionMethodLZ4, chunkSize)
	if err != nil {
		return nil, fmt.Errorf("pack LZ4 .mtlio: %w", err)
	}

	lzfseMtlioPath := filepath.Join(dir, "weights.lzfse.mtlio")
	lzfseMtlioSize, err := packMTLIOFile(lzfseMtlioPath, rawData, metal.MTLIOCompressionMethodLZFSE, chunkSize)
	if err != nil {
		return nil, fmt.Errorf("pack LZFSE .mtlio: %w", err)
	}

	lz4StreamPath := filepath.Join(dir, "weights.lz4")
	lz4Encoded, err := compression.Encode(compression.LZ4, rawData)
	if err != nil {
		return nil, fmt.Errorf("encode CPU LZ4: %w", err)
	}
	if err := os.WriteFile(lz4StreamPath, lz4Encoded, 0o600); err != nil {
		return nil, fmt.Errorf("write CPU LZ4 file: %w", err)
	}

	lzfseStreamPath := filepath.Join(dir, "weights.lzfse")
	lzfseEncoded, err := compression.Encode(compression.LZFSE, rawData)
	if err != nil {
		return nil, fmt.Errorf("encode CPU LZFSE: %w", err)
	}
	if err := os.WriteFile(lzfseStreamPath, lzfseEncoded, 0o600); err != nil {
		return nil, fmt.Errorf("write CPU LZFSE file: %w", err)
	}

	q, err := metalio.NewQueue(dev, metalio.Options{
		Priority: metal.MTLIOPriorityHigh,
		Type:     metal.MTLIOCommandQueueTypeConcurrent,
		Label:    "compressed-weight-stream",
	})
	if err != nil {
		return nil, fmt.Errorf("create metalio queue: %w", err)
	}
	defer q.Close()

	rawFile, err := metalio.OpenFile(dev, rawPath)
	if err != nil {
		return nil, fmt.Errorf("open uncompressed metalio file: %w", err)
	}
	defer rawFile.Close()

	lz4File, err := metalio.OpenCompressedFile(dev, lz4MtlioPath, metal.MTLIOCompressionMethodLZ4)
	if err != nil {
		return nil, fmt.Errorf("open LZ4 metalio file: %w", err)
	}
	defer lz4File.Close()

	lzfseFile, err := metalio.OpenCompressedFile(dev, lzfseMtlioPath, metal.MTLIOCompressionMethodLZFSE)
	if err != nil {
		return nil, fmt.Errorf("open LZFSE metalio file: %w", err)
	}
	defer lzfseFile.Close()

	buf := dev.NewBufferWithLengthOptions(uint(totalBytes), metal.MTLResourceStorageModeShared)
	if buf == nil || buf.GetID() == 0 {
		return nil, fmt.Errorf("allocate %d-byte MTLBuffer failed", totalBytes)
	}
	defer objectivec.ObjectFromID(buf.GetID()).Release()
	bufSlice := unsafe.Slice((*byte)(buf.Contents()), totalBytes)

	measure := func(name string, diskBytes uint64, fn func() error) (pathResult, error) {
		for range cfg.Warmup {
			if err := fn(); err != nil {
				return pathResult{}, fmt.Errorf("%s warmup: %w", name, err)
			}
		}
		clear(bufSlice)
		durs := make([]time.Duration, cfg.Iters)
		for i := range cfg.Iters {
			t0 := time.Now()
			if err := fn(); err != nil {
				return pathResult{}, fmt.Errorf("%s iter %d: %w", name, i, err)
			}
			durs[i] = time.Since(t0)
		}
		gotCRC := crc32.ChecksumIEEE(bufSlice)
		exact := gotCRC == wantCRC && bytes.Equal(bufSlice, rawData)
		return summarize(name, totalBytes, diskBytes, durs, gotCRC, exact), nil
	}

	paths := []struct {
		name      string
		diskBytes uint64
		fn        func() error
	}{
		{
			name:      "metalio (uncompressed)",
			diskBytes: totalBytes,
			fn: func() error {
				return q.LoadBuffer(ctx, rawFile, 0, buf, 0, totalBytes)
			},
		},
		{
			name:      "metalio (LZ4 .mtlio)",
			diskBytes: lz4MtlioSize,
			fn: func() error {
				return q.LoadBuffer(ctx, lz4File, 0, buf, 0, totalBytes)
			},
		},
		{
			name:      "metalio (LZFSE .mtlio)",
			diskBytes: lzfseMtlioSize,
			fn: func() error {
				return q.LoadBuffer(ctx, lzfseFile, 0, buf, 0, totalBytes)
			},
		},
		{
			name:      "cpu x/compression (LZ4)+copy",
			diskBytes: uint64(len(lz4Encoded)),
			fn: func() error {
				comp, err := os.ReadFile(lz4StreamPath)
				if err != nil {
					return err
				}
				dec, err := compression.Decode(compression.LZ4, comp)
				if err != nil {
					return err
				}
				if uint64(len(dec)) != totalBytes {
					return fmt.Errorf("decoded %d bytes, want %d", len(dec), totalBytes)
				}
				copy(bufSlice, dec)
				return nil
			},
		},
		{
			name:      "cpu x/compression (LZFSE)+copy",
			diskBytes: uint64(len(lzfseEncoded)),
			fn: func() error {
				comp, err := os.ReadFile(lzfseStreamPath)
				if err != nil {
					return err
				}
				dec, err := compression.Decode(compression.LZFSE, comp)
				if err != nil {
					return err
				}
				if uint64(len(dec)) != totalBytes {
					return fmt.Errorf("decoded %d bytes, want %d", len(dec), totalBytes)
				}
				copy(bufSlice, dec)
				return nil
			},
		},
	}

	results := make([]pathResult, 0, len(paths))
	allExact := true
	for _, p := range paths {
		res, err := measure(p.name, p.diskBytes, p.fn)
		if err != nil {
			return nil, err
		}
		if !res.Exact {
			allExact = false
		}
		results = append(results, res)
	}

	return &runReport{
		DeviceName:    dev.Name(),
		UnifiedMemory: dev.HasUnifiedMemory(),
		RawBytes:      totalBytes,
		ChunkSize:     uint64(chunkSize),
		WantCRC32:     wantCRC,
		AllExact:      allExact,
		Results:       results,
	}, nil
}

// packMTLIOFile compresses data into an MTLIO-formatted file at path using
// Metal's native MTLIOCompressionContext APIs.
func packMTLIOFile(path string, data []byte, method metal.MTLIOCompressionMethod, chunkSize uintptr) (uint64, error) {
	cctx := metal.MTLIOCreateCompressionContext(path, method, chunkSize)
	if cctx == nil {
		return 0, fmt.Errorf("MTLIOCreateCompressionContext(%q, %s) returned nil", path, method)
	}

	const appendStep = 4 << 20
	for off := 0; off < len(data); off += appendStep {
		end := off + appendStep
		if end > len(data) {
			end = len(data)
		}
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
		return 0, fmt.Errorf("stat packed file %q: %w", path, err)
	}
	return uint64(fi.Size()), nil
}

// generateQuantizedFP16Weights creates a deterministic synthetic weight tensor
// whose byte distribution mirrors quantized/pruned FP16 ML weights: clustered
// small exponents, quantized mantissas, and block-level sparsity (~25% zeros).
func generateQuantizedFP16Weights(totalBytes uint64) []byte {
	data := make([]byte, totalBytes)
	numVals := int(totalBytes / 2)

	var state uint32 = 0x51a7f319
	for i := range numVals {
		state ^= state << 13
		state ^= state >> 17
		state ^= state << 5

		var h uint16
		// ~25% zero weights (pruned/sparse activations or weights).
		if state&0x3 != 0 {
			sign := uint16((state >> 2) & 0x1)
			// Biased FP16 exponents clustered tightly in [11, 14] (~2^-4..2^-1).
			exp := uint16(11 + ((state >> 3) & 0x3))
			// 5-bit quantized mantissa (shifted into top of 10-bit FP16 mantissa).
			mant := uint16(((state >> 5) & 0x1f) << 5)
			h = (sign << 15) | (exp << 10) | mant
		}
		binary.LittleEndian.PutUint16(data[i*2:], h)
	}
	return data
}

func summarize(name string, rawBytes, diskBytes uint64, durs []time.Duration, crc uint32, exact bool) pathResult {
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

	ratio := 1.0
	if diskBytes > 0 {
		ratio = float64(rawBytes) / float64(diskBytes)
	}
	gib := float64(rawBytes) / float64(1<<30)
	var gibs float64
	if med > 0 {
		gibs = gib / med.Seconds()
	}

	return pathResult{
		Name:       name,
		DiskBytes:  diskBytes,
		Ratio:      ratio,
		Median:     med,
		Mean:       sum / time.Duration(len(sorted)),
		Min:        sorted[0],
		Max:        sorted[len(sorted)-1],
		MedianGiBS: gibs,
		CRC32:      crc,
		Exact:      exact,
	}
}
