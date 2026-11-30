//go:build darwin

// Command workgroup-decode compares latency-critical decode steps at
// UserInteractive QoS with os_workgroup against lower-QoS execution
// under competing CPU load.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"slices"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/tmc/apple/x/workgroup"
)

type config struct {
	steps     int
	work      int
	bgWorkers int
}

type modeResult struct {
	Name               string
	RequestedQoS       workgroup.QoSClass
	ReportedQoS        workgroup.QoSClass
	ReportedRelPrio    int
	InWorkgroup        bool
	MaxParallelThreads int
	Steps              int
	Total              time.Duration
	P50                time.Duration
	P95                time.Duration
	P99                time.Duration
	Throughput         float64 // steps/sec
	Checksum           float64
}

func main() {
	cfg := config{}
	flag.IntVar(&cfg.steps, "steps", 200, "number of timed decode steps per mode")
	flag.IntVar(&cfg.work, "work", 32768, "inner-loop FMA operations per decode step")
	flag.IntVar(&cfg.bgWorkers, "bg-workers", runtime.NumCPU(), "number of competing background workers")
	flag.Parse()

	pcore, ecore, err := runBenchmark(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("workgroup-decode: cpus=%d bg-workers=%d steps=%d work=%d max-parallel-threads=%d\n\n",
		runtime.NumCPU(), cfg.bgWorkers, cfg.steps, cfg.work, pcore.MaxParallelThreads)

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "MODE\tQOS (ACTUAL)\tWORKGROUP\tP50\tP95\tP99\tTHROUGHPUT")
	for _, r := range []modeResult{pcore, ecore} {
		wgLabel := "no"
		if r.InWorkgroup {
			wgLabel = "yes"
		}
		fmt.Fprintf(w, "%s\t%s (rel=%d)\t%s\t%s\t%s\t%s\t%.1f steps/s\n",
			r.Name,
			r.ReportedQoS, r.ReportedRelPrio,
			wgLabel,
			r.P50.Round(time.Microsecond),
			r.P95.Round(time.Microsecond),
			r.P99.Round(time.Microsecond),
			r.Throughput,
		)
	}
	w.Flush()

	if pcore.P99 > 0 && ecore.P99 > 0 && ecore.Throughput > 0 {
		fmt.Printf("\nP-core speedup vs %s: %.2fx lower p99 latency, %.2fx higher throughput\n",
			ecore.ReportedQoS, float64(ecore.P99)/float64(pcore.P99),
			pcore.Throughput/ecore.Throughput,
		)
	}
}

func runBenchmark(ctx context.Context, cfg config) (pcore, ecore modeResult, err error) {
	if cfg.steps <= 0 {
		return pcore, ecore, fmt.Errorf("steps must be > 0, got %d", cfg.steps)
	}
	if cfg.work <= 0 {
		return pcore, ecore, fmt.Errorf("work must be > 0, got %d", cfg.work)
	}

	g, err := workgroup.New("com.tmc.apple.workgroup-decode")
	if err != nil {
		return pcore, ecore, fmt.Errorf("create workgroup: %w", err)
	}
	defer g.Close()

	lowQoS := workgroup.Background
	err = workgroup.RunPinned(ctx, lowQoS, nil, func(context.Context) error { return nil })
	if errors.Is(err, workgroup.ErrBackgroundQoSUnavailable) {
		lowQoS = workgroup.Utility
	} else if err != nil {
		return pcore, ecore, err
	}

	// Start competing CPU load at the same QoS as the low-priority mode.
	bgCtx, cancelBg := context.WithCancel(ctx)
	var bgWG sync.WaitGroup
	started := make(chan error, cfg.bgWorkers)
	defer func() {
		cancelBg()
		bgWG.Wait()
	}()
	for i := range cfg.bgWorkers {
		bgWG.Add(1)
		go func(seed int) {
			defer bgWG.Done()
			err := workgroup.RunPinned(bgCtx, lowQoS, nil, func(ctx context.Context) error {
				started <- nil
				var acc float64 = float64(seed + 1)
				for ctx.Err() == nil {
					acc = decodeStep(4096, acc)
				}
				runtime.KeepAlive(acc)
				return nil
			})
			if err != nil {
				started <- err
			}
		}(i)
	}
	for range cfg.bgWorkers {
		if err := <-started; err != nil {
			return pcore, ecore, fmt.Errorf("start competing worker: %w", err)
		}
	}

	pcore, err = measureMode(ctx, "P-core decode", workgroup.UserInteractive, g, cfg.steps, cfg.work)
	if err != nil {
		return pcore, ecore, err
	}
	ecore, err = measureMode(ctx, "Low-priority decode", lowQoS, nil, cfg.steps, cfg.work)
	if err != nil {
		return pcore, ecore, err
	}
	return pcore, ecore, nil
}

func measureMode(ctx context.Context, name string, qos workgroup.QoSClass, g *workgroup.Group, steps, work int) (modeResult, error) {
	res := modeResult{
		Name:         name,
		RequestedQoS: qos,
		InWorkgroup:  g != nil,
		Steps:        steps,
	}
	if g != nil {
		res.MaxParallelThreads = g.MaxParallelThreads()
	}

	latencies := make([]time.Duration, steps)
	err := workgroup.RunPinned(ctx, qos, g, func(ctx context.Context) error {
		cls, rel, err := workgroup.CurrentThreadQoS()
		if err != nil {
			return err
		}
		res.ReportedQoS = cls
		res.ReportedRelPrio = rel

		// Warm up caches and scheduler placement.
		acc := decodeStep(work, 1.0)

		startAll := time.Now()
		for i := range steps {
			t0 := time.Now()
			acc = decodeStep(work, acc)
			latencies[i] = time.Since(t0)
		}
		res.Total = time.Since(startAll)
		res.Checksum = acc
		return nil
	})
	if err != nil {
		return res, err
	}

	slices.Sort(latencies)
	res.P50 = percentile(latencies, 50)
	res.P95 = percentile(latencies, 95)
	res.P99 = percentile(latencies, 99)
	if res.Total > 0 {
		res.Throughput = float64(steps) / res.Total.Seconds()
	}
	return res, nil
}

// decodeStep simulates a tight floating-point token-decode matvec microkernel
// that stays compute-bound without heap allocations.
func decodeStep(iters int, seed float64) float64 {
	a := math.Mod(seed, 1.0) + 0.5
	b := 1.0000001192092896
	c := 0.9999998807907104
	x0, x1, x2, x3 := a, a*0.5, a*0.25, a*0.125
	for range iters {
		x0 = x0*b + c
		x1 = x1*c + b
		x2 = x2*b - c
		x3 = x3*c - b
	}
	return (x0 + x1 + x2 + x3) * 1e-6
}

func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	idx := (len(sorted)*p + 99) / 100 - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
