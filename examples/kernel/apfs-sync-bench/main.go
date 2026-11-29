//go:build darwin

// Command apfs-sync-bench benchmarks macOS durability sync primitives
// (fsync vs F_BARRIERFSYNC vs F_FULLFSYNC) and inspects local APFS volume
// snapshots via fs_snapshot_list(2) using x/apfs with zero cgo.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/tmc/apple/x/apfs"
)

const blockSize = 4096

type benchResult struct {
	name string
	p50  time.Duration
	p95  time.Duration
	avg  time.Duration
	ops  float64
}

func main() {
	iters := flag.Int("iters", 20, "iterations per sync mode")
	mount := flag.String("mount", "/", "APFS volume mount path to inspect for snapshots")
	flag.Parse()

	if *iters <= 0 {
		log.Fatal("-iters must be > 0")
	}

	root, err := os.MkdirTemp("", "apfs-sync-bench-*")
	must(err, "mkdirtemp")
	defer os.RemoveAll(root)

	fmt.Printf("apfs-sync-bench (iters=%d, block=%dB, mount=%s)\n\n", *iters, blockSize, *mount)

	runSyncBench(root, *iters)
	fmt.Println()
	inspectSnapshots(*mount)
}

func runSyncBench(root string, iters int) {
	modes := []struct {
		name string
		sync func(*os.File) error
	}{
		{"os.File.Sync (fsync)", func(f *os.File) error { return f.Sync() }},
		{"apfs.BarrierSync (F_BARRIERFSYNC)", apfs.BarrierSync},
		{"apfs.FullSync (F_FULLFSYNC)", func(f *os.File) error { return apfs.FullSync(f.Fd()) }},
	}

	fmt.Printf("[Part A] NVMe Durability Sync Benchmark (%d x 4 KiB writes)\n", iters)
	fmt.Printf("  %-35s %10s %10s %10s %10s\n", "Mode", "p50", "p95", "Avg", "Ops/s")
	fmt.Printf("  %-35s %10s %10s %10s %10s\n",
		"-----------------------------------", "----------", "----------", "----------", "----------")

	results := make([]benchResult, 0, len(modes))
	for i, m := range modes {
		path := filepath.Join(root, fmt.Sprintf("bench-%d.dat", i))
		res := benchMode(path, m.name, iters, m.sync)
		results = append(results, res)
		fmt.Printf("  %-35s %10s %10s %10s %10.1f\n",
			res.name, fmtDur(res.p50), fmtDur(res.p95), fmtDur(res.avg), res.ops)
	}

	barrierAvg := results[1].avg
	fullAvg := results[2].avg
	if barrierAvg > 0 && fullAvg > 0 {
		fmt.Printf("\n  BarrierSync vs FullSync speedup: %.2fx (avg %s vs %s)\n",
			float64(fullAvg)/float64(barrierAvg), fmtDur(barrierAvg), fmtDur(fullAvg))
	}
}

func benchMode(path, name string, iters int, syncFn func(*os.File) error) benchResult {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
	must(err, "open bench file")
	defer f.Close()

	buf := make([]byte, blockSize)
	// Warm up allocation and kernel paths before timing.
	buf[0] = 0xFF
	_, err = f.WriteAt(buf, 0)
	must(err, "warmup write")
	must(syncFn(f), "warmup "+name)

	durs := make([]time.Duration, iters)
	var total time.Duration
	for i := range iters {
		buf[0] = byte(i + 1)
		buf[blockSize-1] = byte(i ^ 0x5A)
		t0 := time.Now()
		if _, err := f.WriteAt(buf, 0); err != nil {
			log.Fatalf("%s write: %v", name, err)
		}
		if err := syncFn(f); err != nil {
			log.Fatalf("%s: %v", name, err)
		}
		d := time.Since(t0)
		durs[i] = d
		total += d
	}

	slices.Sort(durs)
	avg := total / time.Duration(iters)
	ops := float64(iters) / total.Seconds()
	return benchResult{
		name: name,
		p50:  percentile(durs, 50),
		p95:  percentile(durs, 95),
		avg:  avg,
		ops:  ops,
	}
}

func inspectSnapshots(mount string) {
	fmt.Printf("[Part B] APFS Volume Snapshots on %q (unprivileged fs_snapshot_list)\n", mount)
	snaps, err := apfs.ListSnapshots(mount)
	if err != nil {
		if errors.Is(err, apfs.ErrUnsupported) {
			fmt.Printf("  snapshots unsupported on %q: %v\n", mount, err)
			return
		}
		log.Fatalf("list snapshots %q: %v", mount, err)
	}
	fmt.Printf("  found %d snapshot(s)\n", len(snaps))
	for i, s := range snaps {
		fmt.Printf("  %2d. %s\n", i+1, s)
	}
}

func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := (len(sorted)*p + 99) / 100
	if idx > 0 {
		idx--
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func fmtDur(d time.Duration) string {
	switch {
	case d >= time.Millisecond:
		return fmt.Sprintf("%.2f ms", float64(d)/float64(time.Millisecond))
	case d >= time.Microsecond:
		return fmt.Sprintf("%.1f µs", float64(d)/float64(time.Microsecond))
	default:
		return fmt.Sprintf("%d ns", d.Nanoseconds())
	}
}

func must(err error, op string) {
	if err != nil {
		log.Fatalf("%s: %v", op, err)
	}
}
