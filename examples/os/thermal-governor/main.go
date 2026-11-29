//go:build darwin

// Command thermal-governor demonstrates github.com/tmc/apple/x/thermal.
//
// It prints the live host thermal state, AC/battery power source, and an
// initial SoC power sample, then runs a short synthetic compute workload while
// watching thermal state, evaluates the benchmark qualification gate, and
// reports energy per token.
//
// Run directly:
//
//	go run ./examples/os/thermal-governor
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"sync/atomic"
	"time"

	"github.com/tmc/apple/x/thermal"
)

type config struct {
	duration time.Duration
	interval time.Duration
	tokens   int
}

func main() {
	var cfg config
	flag.DurationVar(&cfg.duration, "duration", 600*time.Millisecond, "synthetic workload duration")
	flag.DurationVar(&cfg.interval, "interval", 150*time.Millisecond, "thermal watch and power sample interval")
	flag.IntVar(&cfg.tokens, "tokens", 512, "synthetic token count for J/token calculation")
	flag.Parse()

	if err := run(context.Background(), os.Stdout, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "thermal-governor: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, w io.Writer, cfg config) error {
	if cfg.duration <= 0 {
		cfg.duration = 600 * time.Millisecond
	}
	if cfg.interval <= 0 {
		cfg.interval = 150 * time.Millisecond
	}
	if cfg.tokens <= 0 {
		cfg.tokens = 512
	}

	fmt.Fprintln(w, "== Host Status ==")
	baseline := thermal.SampleSnapshot(ctx, min(cfg.interval, 250*time.Millisecond))
	fmt.Fprintf(w, "  thermal state : %s\n", baseline.State)
	fmt.Fprintf(w, "  power source  : %s\n", baseline.PowerSource)
	if baseline.Power != nil {
		fmt.Fprintf(w, "  idle power    : %.2f W combined (CPU %.2f W, GPU %.2f W, ANE %.2f W; %d samples)\n",
			baseline.Power.Average.Combined,
			baseline.Power.Average.CPU,
			baseline.Power.Average.GPU,
			baseline.Power.Average.ANE,
			baseline.Power.Samples,
		)
	} else {
		fmt.Fprintf(w, "  idle power    : unavailable (%v)\n", baseline.PowerErr)
	}

	fmt.Fprintf(w, "\n== Synthetic Compute Workload (%s, %d synthetic tokens) ==\n", cfg.duration, cfg.tokens)
	gov := thermal.NewGovernor(thermal.DefaultGate())
	gov.SampleInterval = cfg.interval

	var watchCount atomic.Int64
	var sink float64

	report, err := gov.Measure(ctx, func(workCtx context.Context) error {
		watchCtx, cancelWatch := context.WithCancel(workCtx)
		watchDone := make(chan struct{})
		go func() {
			defer close(watchDone)
			_ = thermal.Watch(watchCtx, cfg.interval, func(s thermal.Snapshot) {
				n := watchCount.Add(1)
				fmt.Fprintf(w, "  [watch #%d] state=%s power=%s\n", n, s.State, s.PowerSource)
			})
		}()

		sink = syntheticWorkload(workCtx, cfg.duration)
		cancelWatch()
		<-watchDone
		return workCtx.Err()
	})
	if err != nil {
		return err
	}
	_ = sink

	fmt.Fprintln(w, "\n== Benchmark Qualification & Energy Summary ==")
	fmt.Fprintf(w, "  elapsed       : %s\n", report.Duration.Round(time.Millisecond))
	fmt.Fprintf(w, "  watch samples : %d\n", watchCount.Load())
	fmt.Fprintf(w, "  thermal       : %s -> %s\n", report.Before.State, report.After.State)
	fmt.Fprintf(w, "  power source  : %s -> %s\n", report.Before.PowerSource, report.After.PowerSource)
	if report.GateErr == nil {
		fmt.Fprintln(w, "  gate verdict  : PASS (qualified)")
	} else {
		fmt.Fprintf(w, "  gate verdict  : FAIL (%v)\n", report.GateErr)
	}

	if report.After.Power != nil {
		p := report.After.Power
		jpt, _ := report.JoulesPerToken(cfg.tokens)
		fmt.Fprintf(w, "  energy        : %.3f J combined (CPU %.3f J, GPU %.3f J, ANE %.3f J)\n",
			p.Energy.Combined, p.Energy.CPU, p.Energy.GPU, p.Energy.ANE)
		fmt.Fprintf(w, "  average power : %.2f W combined (CPU %.2f W, GPU %.2f W, ANE %.2f W; %d samples)\n",
			p.Average.Combined, p.Average.CPU, p.Average.GPU, p.Average.ANE, p.Samples)
		fmt.Fprintf(w, "  efficiency    : %.5f J/token (%d tokens)\n", jpt, cfg.tokens)
	} else {
		fmt.Fprintf(w, "  energy        : unavailable (%v)\n", report.After.PowerErr)
		fmt.Fprintln(w, "  efficiency    : unavailable (no power samples)")
	}
	return nil
}

// syntheticWorkload performs bounded floating-point arithmetic until d elapses
// or ctx is canceled.
func syntheticWorkload(ctx context.Context, d time.Duration) float64 {
	deadline := time.Now().Add(d)
	var acc float64
	for i := 1; time.Now().Before(deadline); i++ {
		if i&0x3fff == 0 && ctx.Err() != nil {
			break
		}
		x := float64(i) * 0.0001
		acc += math.Sin(x)*math.Cos(x) + math.Sqrt(x+1)
	}
	return acc
}
