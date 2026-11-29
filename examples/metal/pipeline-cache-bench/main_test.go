//go:build darwin

package main

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("METALCACHE_BENCH_RELOAD") == "1" {
		if err := runReloadChildFromEnv(); err != nil {
			fmt.Fprintf(os.Stderr, "reload child: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestPipelineCacheBench(t *testing.T) {
	nonce := fmt.Sprintf("test-%d", time.Now().UnixNano())
	report, err := runBenchmark(t.TempDir(), nonce, 4096)
	if err != nil {
		t.Fatalf("runBenchmark: %v", err)
	}
	if report.ArchiveBytes <= 0 {
		t.Fatalf("expected non-empty archive, got %d bytes", report.ArchiveBytes)
	}
	if !report.BitIdentical || report.MatchedKernels != numKernels {
		t.Fatalf("bit-identical check failed: matched %d/%d", report.MatchedKernels, numKernels)
	}
	if !report.InvalidatedOnMutation {
		t.Fatal("expected archive invalidation on MSL mutation")
	}
	if !report.StrictMissAfterMutate {
		t.Fatal("expected strict pipeline lookup miss after MSL mutation")
	}
	if report.Metal4Supported && !report.Metal4BitIdentical {
		t.Fatal("Metal 4 archive outputs were not bit-identical")
	}
	t.Logf("MTLBinaryArchive: cold_pipes=%v warm_pipes=%v speedup=%.2fx archive=%dB",
		report.ColdPipelines.Round(time.Microsecond),
		report.WarmPipelines.Round(time.Microsecond),
		report.PipelineSpeedup,
		report.ArchiveBytes)
	if report.Metal4Supported {
		t.Logf("Metal 4 Archive:  cold_total=%v warm_pipes=%v speedup=%.2fx archive=%dB",
			report.Metal4ColdTotal.Round(time.Microsecond),
			report.Metal4WarmPipelines.Round(time.Microsecond),
			report.Metal4PipelineSpeedup,
			report.Metal4ArchiveBytes)
	}
}
