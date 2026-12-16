//go:build darwin

// Command layoutprobe is an opt-in Apple Neural Engine empirical probe that
// measures per-host tensor width constraints, width-lane batching with
// multi-surface reuse, fused QKV projection boundaries, fused residual add,
// and chunked SwiGLU FFN with a non-divisible tail.
//
// Each mode validates numerical parity against a float64 CPU oracle before
// reporting dispatch counts, latency, or throughput. No hardware-specific
// width limits are hardcoded into preflight checks: the layout matrix executes
// each width independently and records compile, load, eval, and parity status
// separately for the current host.
//
//	go run ./examples/ane/layoutprobe -mode=all
//	go run ./examples/ane/layoutprobe -mode=layout -json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/tmc/apple/x/ane"
)

type probeConfig struct {
	mode      string
	jsonOut   bool
	jsonFile  string
	dim       int
	layoutDim int
	spatial   int
	batchSize int
	ffnHidden int
	ffnChunk  int
	warmup    int
	iters     int
	seed      int64
}

type hostInfo struct {
	GOOS         string `json:"goos"`
	GOARCH       string `json:"goarch"`
	Product      string `json:"product"`
	Architecture string `json:"architecture"`
	NumCores     uint32 `json:"num_cores"`
	BuildVersion string `json:"build_version"`
	SubType      string `json:"sub_type"`
	IsVM         bool   `json:"is_vm"`
}

type probeReport struct {
	Host      hostInfo          `json:"host"`
	Mode      string            `json:"mode"`
	ElapsedMS float64           `json:"elapsed_ms"`
	Layout    *layoutReport     `json:"layout,omitempty"`
	Batch     *batchReport      `json:"batch,omitempty"`
	QKV       *qkvReport        `json:"qkv,omitempty"`
	Residual  *residualReport   `json:"residual,omitempty"`
	FFN       *chunkedFFNReport `json:"ffn,omitempty"`
	Errors    []string          `json:"errors,omitempty"`
}

func main() {
	var cfg probeConfig
	flag.StringVar(&cfg.mode, "mode", "all", "probe mode: all|layout|batch|qkv|residual|ffn")
	flag.BoolVar(&cfg.jsonOut, "json", false, "emit machine-readable JSON report to stdout")
	flag.StringVar(&cfg.jsonFile, "json-out", "", "optional path to write machine-readable JSON report")
	flag.IntVar(&cfg.dim, "dim", 128, "model channel dimension for batch/qkv/residual/ffn modes")
	flag.IntVar(&cfg.layoutDim, "layout-dim", 32, "channel dimension for per-host layout matrix sweep")
	flag.IntVar(&cfg.spatial, "spatial", 64, "spatial width for batch/qkv/residual/ffn modes")
	flag.IntVar(&cfg.batchSize, "batch", 8, "active width-lane batch size for batch mode")
	flag.IntVar(&cfg.ffnHidden, "ffn-hidden", 300, "total FFN intermediate width for chunked FFN mode")
	flag.IntVar(&cfg.ffnChunk, "ffn-chunk", 128, "chunk width for chunked FFN mode (non-divisible tail when ffn-hidden % ffn-chunk != 0)")
	flag.IntVar(&cfg.warmup, "warmup", 3, "warmup iterations per timing benchmark")
	flag.IntVar(&cfg.iters, "iters", 15, "measured iterations per timing benchmark")
	flag.Int64Var(&cfg.seed, "seed", 1, "deterministic RNG seed")
	flag.Parse()

	if err := validateConfig(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "layoutprobe: %v\n", err)
		os.Exit(2)
	}

	if err := run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "layoutprobe: %v\n", err)
		os.Exit(1)
	}
}

func validateConfig(cfg probeConfig) error {
	switch cfg.mode {
	case "all", "layout", "batch", "qkv", "residual", "ffn":
	default:
		return fmt.Errorf("invalid -mode %q (want all|layout|batch|qkv|residual|ffn)", cfg.mode)
	}
	if cfg.dim <= 0 || cfg.layoutDim <= 0 || cfg.spatial <= 0 {
		return fmt.Errorf("dimensions must be positive (dim=%d layout-dim=%d spatial=%d)", cfg.dim, cfg.layoutDim, cfg.spatial)
	}
	if cfg.warmup < 0 || cfg.iters <= 0 {
		return fmt.Errorf("invalid timing counts (warmup=%d iters=%d)", cfg.warmup, cfg.iters)
	}
	return nil
}

func run(cfg probeConfig) error {
	start := time.Now()
	info, err := ane.Probe()
	if err != nil {
		return fmt.Errorf("ane.Probe: %w", err)
	}
	if !info.HasANE {
		return fmt.Errorf("no Apple Neural Engine reported on this host")
	}

	c, err := ane.Open()
	if err != nil {
		return fmt.Errorf("ane.Open: %w", err)
	}
	defer c.Close()

	rep := probeReport{
		Host: hostInfo{
			GOOS:         runtime.GOOS,
			GOARCH:       runtime.GOARCH,
			Product:      info.Product,
			Architecture: info.Architecture,
			NumCores:     info.NumCores,
			BuildVersion: info.BuildVersion,
			SubType:      info.SubType,
			IsVM:         info.IsVM,
		},
		Mode: cfg.mode,
	}

	if !cfg.jsonOut {
		fmt.Printf("Host: %s (%s, %d ANE cores, build %s, subtype %s, vm=%v)\n\n",
			rep.Host.Product, rep.Host.Architecture, rep.Host.NumCores,
			rep.Host.BuildVersion, rep.Host.SubType, rep.Host.IsVM)
	}

	wantMode := func(name string) bool {
		return cfg.mode == "all" || cfg.mode == name
	}

	if wantMode("layout") {
		lr, err := runLayoutProbe(c, cfg)
		rep.Layout = lr
		if err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("layout: %v", err))
		}
		if !cfg.jsonOut && lr != nil {
			printLayoutReport(lr)
		}
	}

	if wantMode("batch") {
		br, err := runBatchProbe(c, cfg)
		rep.Batch = br
		if err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("batch: %v", err))
		}
		if !cfg.jsonOut && br != nil {
			printBatchReport(br)
		}
	}

	if wantMode("qkv") {
		qr, err := runQKVProbe(c, cfg)
		rep.QKV = qr
		if err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("qkv: %v", err))
		}
		if !cfg.jsonOut && qr != nil {
			printQKVReport(qr)
		}
	}

	if wantMode("residual") {
		rr, err := runResidualProbe(c, cfg)
		rep.Residual = rr
		if err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("residual: %v", err))
		}
		if !cfg.jsonOut && rr != nil {
			printResidualReport(rr)
		}
	}

	if wantMode("ffn") {
		fr, err := runChunkedFFNProbe(c, cfg)
		rep.FFN = fr
		if err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("ffn: %v", err))
		}
		if !cfg.jsonOut && fr != nil {
			printChunkedFFNReport(fr)
		}
	}

	rep.ElapsedMS = float64(time.Since(start).Nanoseconds()) / 1e6

	if cfg.jsonFile != "" {
		raw, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return fmt.Errorf("marshal json report: %w", err)
		}
		if err := os.WriteFile(cfg.jsonFile, append(raw, '\n'), 0o644); err != nil {
			return fmt.Errorf("write json report: %w", err)
		}
	}

	if cfg.jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			return fmt.Errorf("encode json report: %w", err)
		}
	} else {
		fmt.Printf("Total elapsed: %.1f ms\n", rep.ElapsedMS)
	}

	if len(rep.Errors) > 0 {
		return fmt.Errorf("%d mode(s) failed: %v", len(rep.Errors), rep.Errors)
	}
	return nil
}
