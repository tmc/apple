//go:build darwin

// Command daemon-activity demonstrates github.com/tmc/apple/x/daemon.
//
// It queries SMAppService status, acquires a latency-critical daemon.Guard
// (NSProcessInfo activity + IOKit PreventUserIdleSystemSleep assertion),
// verifies the live IOPMAssertionID in "pmset -g assertions", measures
// high-frequency timer wake jitter (p50/p95/p99) while guarded, releases
// the guard, and confirms the assertion disappears from pmset.
//
// Run directly:
//
//	CGO_ENABLED=0 go run ./examples/os/daemon-activity
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/tmc/apple/x/daemon"
)

type config struct {
	reason  string
	samples int
	period  time.Duration
}

type jitterStats struct {
	samples int
	period  time.Duration
	min     time.Duration
	p50     time.Duration
	p95     time.Duration
	p99     time.Duration
	max     time.Duration
}

func main() {
	var cfg config
	flag.StringVar(&cfg.reason, "reason", "daemon-activity latency-critical worker", "assertion and activity reason")
	flag.IntVar(&cfg.samples, "samples", 200, "number of timer wake samples")
	flag.DurationVar(&cfg.period, "period", 2*time.Millisecond, "target timer wake period")
	flag.Parse()

	if err := run(context.Background(), os.Stdout, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "daemon-activity: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, w io.Writer, cfg config) error {
	if cfg.reason == "" {
		cfg.reason = "daemon-activity latency-critical worker"
	}
	if cfg.samples <= 0 {
		cfg.samples = 200
	}
	if cfg.period <= 0 {
		cfg.period = 2 * time.Millisecond
	}

	pid := os.Getpid()
	reason := fmt.Sprintf("%s (pid=%d)", cfg.reason, pid)

	fmt.Fprintln(w, "== Service Status ==")
	fmt.Fprintf(w, "  pid            : %d\n", pid)
	fmt.Fprintf(w, "  service status : %s\n", daemon.ServiceStatus())

	fmt.Fprintln(w, "\n== Acquire Latency-Critical Guard ==")
	guard, err := daemon.AcquireLatencyCritical(reason)
	if err != nil {
		return err
	}
	stopSig := guard.CloseOnSignal(os.Interrupt, syscall.SIGTERM)
	defer stopSig()
	defer guard.Close()

	id := guard.AssertionID()
	fmt.Fprintf(w, "  assertion kind : %s\n", guard.Assertion().Kind())
	fmt.Fprintf(w, "  assertion id   : %d (0x%x)\n", id, id)
	fmt.Fprintf(w, "  activity opts  : 0x%x\n", uint64(guard.Activity().Options()))
	fmt.Fprintf(w, "  reason         : %s\n", reason)

	fmt.Fprintln(w, "\n== pmset Verification (Active) ==")
	activeLine, err := findPMSetAssertion(ctx, pid, id, reason)
	if err != nil {
		return fmt.Errorf("verify active assertion: %w", err)
	}
	if activeLine == "" {
		return fmt.Errorf("assertion id=%d (%q) not found in pmset -g assertions", id, reason)
	}
	fmt.Fprintf(w, "  pmset live     : yes\n")
	fmt.Fprintf(w, "  pmset entry    : %s\n", activeLine)

	fmt.Fprintf(w, "\n== High-Frequency Timer Wake Jitter (%d ticks @ %s) ==\n", cfg.samples, cfg.period)
	stats, err := measureTimerJitter(ctx, cfg.samples, cfg.period)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "  samples        : %d\n", stats.samples)
	fmt.Fprintf(w, "  period         : %s\n", stats.period)
	fmt.Fprintf(w, "  min            : %s\n", formatJitter(stats.min))
	fmt.Fprintf(w, "  p50            : %s\n", formatJitter(stats.p50))
	fmt.Fprintf(w, "  p95            : %s\n", formatJitter(stats.p95))
	fmt.Fprintf(w, "  p99            : %s\n", formatJitter(stats.p99))
	fmt.Fprintf(w, "  max            : %s\n", formatJitter(stats.max))

	fmt.Fprintln(w, "\n== Release & pmset Verification (After Close) ==")
	if err := guard.Close(); err != nil {
		return fmt.Errorf("guard close: %w", err)
	}
	afterLine, err := findPMSetAssertion(ctx, pid, id, reason)
	if err != nil {
		return fmt.Errorf("verify released assertion: %w", err)
	}
	if afterLine != "" {
		return fmt.Errorf("assertion id=%d still present after Close: %s", id, afterLine)
	}
	fmt.Fprintf(w, "  guard closed   : yes\n")
	fmt.Fprintf(w, "  pmset live     : no (assertion %d released)\n", id)
	return nil
}

func findPMSetAssertion(ctx context.Context, pid int, id uint32, reason string) (string, error) {
	out, err := exec.CommandContext(ctx, "pmset", "-g", "assertions").Output()
	if err != nil {
		return "", fmt.Errorf("pmset -g assertions: %w", err)
	}
	pidPrefix := fmt.Sprintf("pid %d(", pid)
	hexID := fmt.Sprintf("%x]", id)
	for _, line := range strings.Split(string(out), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.Contains(trimmed, pidPrefix) &&
			strings.Contains(trimmed, reason) &&
			strings.Contains(strings.ToLower(trimmed), strings.ToLower(hexID)) {
			return trimmed, nil
		}
	}
	return "", nil
}

func measureTimerJitter(ctx context.Context, samples int, period time.Duration) (jitterStats, error) {
	jitters := make([]time.Duration, 0, samples)
	timer := time.NewTimer(period)
	defer timer.Stop()

	for range samples {
		target := time.Now().Add(period)
		timer.Reset(period)
		select {
		case <-ctx.Done():
			return jitterStats{}, ctx.Err()
		case now := <-timer.C:
			j := now.Sub(target)
			if j < 0 {
				j = -j
			}
			jitters = append(jitters, j)
		}
	}
	slices.Sort(jitters)
	return jitterStats{
		samples: len(jitters),
		period:  period,
		min:     jitters[0],
		p50:     percentile(jitters, 50),
		p95:     percentile(jitters, 95),
		p99:     percentile(jitters, 99),
		max:     jitters[len(jitters)-1],
	}, nil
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

func formatJitter(d time.Duration) string {
	return fmt.Sprintf("%.1f us", float64(d)/float64(time.Microsecond))
}
