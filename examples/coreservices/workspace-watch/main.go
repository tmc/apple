//go:build darwin

// Command workspace-watch demonstrates github.com/tmc/apple/x/fswatch for
// live workspace triggers (RAG re-indexing, coding-agent watches, Metal shader
// hot-reload).
//
// In -demo mode (the default when no directories are passed), it creates a
// temporary workspace, exercises create/modify/rename/delete events alongside
// ignored .git and build writes, verifies coalescing of rapid edits, and
// reports FSEvents delivery latency (p50/p95 in ms).
//
// Passing one or more directory arguments watches those directories live until
// interrupted or -duration elapses.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/tmc/apple/x/fswatch"
)

type demoConfig struct {
	latency  time.Duration
	debounce time.Duration
	samples  int
	ignore   []string
}

type demoReport struct {
	workspaceDir       string
	trackedEvents      int
	ignoredLeaked      int
	rapidWrites        int
	coalescedDelivered int
	latencies          []time.Duration
	p50                time.Duration
	p95                time.Duration
	minLatency         time.Duration
	maxLatency         time.Duration
}

func main() {
	demoFlag := flag.Bool("demo", false, "run self-contained demo in a temporary workspace")
	latency := flag.Duration("latency", 15*time.Millisecond, "FSEvents kernel latency")
	debounce := flag.Duration("debounce", 150*time.Millisecond, "user-space debounce window")
	samples := flag.Int("samples", 12, "number of latency probe writes in -demo mode")
	ignoreCSV := flag.String("ignore", "build/,node_modules/,*.tmp", "comma-separated gitignore-style patterns")
	duration := flag.Duration("duration", 0, "optional duration limit for live directory watch mode")
	flag.Parse()

	ignorePatterns := splitCSV(*ignoreCSV)
	dirs := flag.Args()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *demoFlag || len(dirs) == 0 {
		rep, err := runDemo(ctx, demoConfig{
			latency:  *latency,
			debounce: *debounce,
			samples:  *samples,
			ignore:   ignorePatterns,
		}, os.Stdout)
		if err != nil {
			fmt.Fprintf(os.Stderr, "workspace-watch: %v\n", err)
			os.Exit(1)
		}
		if rep.ignoredLeaked > 0 {
			fmt.Fprintf(os.Stderr, "workspace-watch: %d ignored paths leaked through filter\n", rep.ignoredLeaked)
			os.Exit(1)
		}
		return
	}

	if *duration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *duration)
		defer cancel()
	}

	if err := watchDirs(ctx, dirs, fswatch.Options{
		Latency:      *latency,
		Debounce:     *debounce,
		FileEvents:   true,
		IgnoreDotGit: true,
		Ignore:       ignorePatterns,
	}, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "workspace-watch: %v\n", err)
		os.Exit(1)
	}
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func watchDirs(ctx context.Context, dirs []string, opts fswatch.Options, out io.Writer) error {
	w, err := fswatch.Watch(ctx, dirs, opts)
	if err != nil {
		return err
	}
	defer w.Close()

	fmt.Fprintf(out, "watching %s (latency=%s debounce=%s ignore=%v)\n",
		strings.Join(dirs, ", "), opts.Latency, opts.Debounce, opts.Ignore)

	for batch := range w.Events() {
		fmt.Fprintf(out, "--- batch (%d events) ---\n", len(batch))
		for _, ev := range batch {
			fmt.Fprintf(out, "%s id=%d flags=%-24s path=%s\n",
				ev.Time.Format("15:04:05.000"), ev.EventID, ev.Flags, ev.Path)
		}
	}
	return nil
}

func runDemo(ctx context.Context, cfg demoConfig, out io.Writer) (demoReport, error) {
	if cfg.samples <= 0 {
		cfg.samples = 10
	}
	if cfg.latency <= 0 {
		cfg.latency = 15 * time.Millisecond
	}
	if cfg.debounce <= 0 {
		cfg.debounce = 150 * time.Millisecond
	}

	rawDir, err := os.MkdirTemp("", "workspace-watch-demo-*")
	if err != nil {
		return demoReport{}, err
	}
	defer os.RemoveAll(rawDir)

	dir, err := filepath.EvalSymlinks(rawDir)
	if err != nil {
		dir = rawDir
	}

	for _, sub := range []string{".git", "build", "src", "kernels"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			return demoReport{}, err
		}
	}

	rep := demoReport{
		workspaceDir: dir,
		rapidWrites:  10,
	}

	fmt.Fprintf(out, "workspace-watch demo\n")
	fmt.Fprintf(out, "workspace: %s\n", dir)
	fmt.Fprintf(out, "options:   latency=%s debounce=%s ignoreDotGit=true ignore=%v\n\n",
		cfg.latency, cfg.debounce, cfg.ignore)

	// Phase 1 & 2: Watch with ignore rules and debouncing enabled.
	watchCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	w, err := fswatch.Watch(watchCtx, []string{dir}, fswatch.Options{
		Latency:      cfg.latency,
		Debounce:     cfg.debounce,
		FileEvents:   true,
		IgnoreDotGit: true,
		Ignore:       cfg.ignore,
	})
	if err != nil {
		return rep, err
	}
	defer w.Close()

	// Allow FSEvents stream to register before issuing mutations.
	time.Sleep(50 * time.Millisecond)

	// Phase 1: Ignored writes + create/modify/rename/delete burst.
	ignoredFiles := []string{
		filepath.Join(dir, ".git", "HEAD"),
		filepath.Join(dir, ".git", "index"),
		filepath.Join(dir, "build", "shader.air"),
		filepath.Join(dir, "src", "draft.tmp"),
	}
	for _, p := range ignoredFiles {
		if err := os.WriteFile(p, []byte("ignored\n"), 0o644); err != nil {
			return rep, err
		}
	}

	srcFile := filepath.Join(dir, "src", "agent.go")
	renamedFile := filepath.Join(dir, "src", "agent_v2.go")
	if err := os.WriteFile(srcFile, []byte("package src\n"), 0o644); err != nil {
		return rep, err
	}
	if err := os.WriteFile(srcFile, []byte("package src\n// updated\n"), 0o644); err != nil {
		return rep, err
	}
	if err := os.Rename(srcFile, renamedFile); err != nil {
		return rep, err
	}
	if err := os.Remove(renamedFile); err != nil {
		return rep, err
	}

	seen := make(map[string]fswatch.Flags)
	deadline := time.After(4 * time.Second)
	for {
		if _, ok1 := seen[srcFile]; ok1 {
			if _, ok2 := seen[renamedFile]; ok2 {
				break
			}
		}
		select {
		case batch, ok := <-w.Events():
			if !ok {
				return rep, fmt.Errorf("watcher closed unexpectedly during phase 1")
			}
			for _, ev := range batch {
				if isIgnoredPath(ev.Path) {
					rep.ignoredLeaked++
					continue
				}
				rep.trackedEvents++
				seen[ev.Path] |= ev.Flags
				fmt.Fprintf(out, "  [burst] %-24s %s\n", ev.Flags, relOrBase(dir, ev.Path))
			}
		case <-deadline:
			return rep, fmt.Errorf("timed out waiting for burst events (seen=%v)", seen)
		}
	}

	// Phase 2: Rapid edits coalesced by debounce window.
	kernelFile := filepath.Join(dir, "kernels", "attention.metal")
	for i := 0; i < rep.rapidWrites; i++ {
		body := fmt.Sprintf("kernel void attn_%d() {}\n", i)
		if err := os.WriteFile(kernelFile, []byte(body), 0o644); err != nil {
			return rep, err
		}
	}

	coalesceDeadline := time.After(3 * time.Second)
	for rep.coalescedDelivered == 0 {
		select {
		case batch, ok := <-w.Events():
			if !ok {
				return rep, fmt.Errorf("watcher closed unexpectedly during phase 2")
			}
			for _, ev := range batch {
				if isIgnoredPath(ev.Path) {
					rep.ignoredLeaked++
					continue
				}
				if ev.Path == kernelFile {
					rep.coalescedDelivered++
					fmt.Fprintf(out, "  [coalesce] %-21s %s\n", ev.Flags, relOrBase(dir, ev.Path))
				}
			}
		case <-coalesceDeadline:
			return rep, fmt.Errorf("timed out waiting for coalesced kernel edit")
		}
	}

	// Drain any trailing event briefly so we report accurate coalescing count.
	drainTimer := time.NewTimer(cfg.debounce + 40*time.Millisecond)
	defer drainTimer.Stop()
drainLoop:
	for {
		select {
		case batch, ok := <-w.Events():
			if !ok {
				break drainLoop
			}
			for _, ev := range batch {
				if isIgnoredPath(ev.Path) {
					rep.ignoredLeaked++
				} else if ev.Path == kernelFile {
					rep.coalescedDelivered++
				}
			}
		case <-drainTimer.C:
			break drainLoop
		}
	}

	if err := w.Close(); err != nil {
		return rep, err
	}

	// Phase 3: Measure raw FSEvents delivery latency (Debounce: 0).
	probeDir := filepath.Join(dir, "probes")
	if err := os.MkdirAll(probeDir, 0o755); err != nil {
		return rep, err
	}

	probeWatcher, err := fswatch.Watch(watchCtx, []string{probeDir}, fswatch.Options{
		Latency:    10 * time.Millisecond,
		Debounce:   0,
		FileEvents: true,
	})
	if err != nil {
		return rep, err
	}
	defer probeWatcher.Close()

	time.Sleep(50 * time.Millisecond)

	latencies := make([]time.Duration, 0, cfg.samples)
	for i := 0; i < cfg.samples; i++ {
		p := filepath.Join(probeDir, fmt.Sprintf("probe-%02d.txt", i))
		start := time.Now()
		if err := os.WriteFile(p, []byte("probe\n"), 0o644); err != nil {
			return rep, err
		}
		got := false
		probeTimeout := time.After(3 * time.Second)
		for !got {
			select {
			case batch, ok := <-probeWatcher.Events():
				if !ok {
					return rep, fmt.Errorf("probe watcher closed early")
				}
				for _, ev := range batch {
					if ev.Path == p {
						latencies = append(latencies, time.Since(start))
						got = true
						break
					}
				}
			case <-probeTimeout:
				return rep, fmt.Errorf("timed out waiting for probe %d", i)
			}
		}
		// Space probes past the FSEvents latency window so NoDefer delivers
		// each probe immediately rather than coalescing with the prior probe.
		time.Sleep(25 * time.Millisecond)
	}

	rep.latencies = latencies
	rep.p50 = percentile(latencies, 0.50)
	rep.p95 = percentile(latencies, 0.95)
	rep.minLatency = slices.Min(latencies)
	rep.maxLatency = slices.Max(latencies)

	fmt.Fprintf(out, "\nsummary:\n")
	fmt.Fprintf(out, "  ignored writes filtered: %d/%d (leaked=%d)\n",
		len(ignoredFiles)-rep.ignoredLeaked, len(ignoredFiles), rep.ignoredLeaked)
	fmt.Fprintf(out, "  rapid edits coalesced:   %d writes -> %d delivered event(s)\n",
		rep.rapidWrites, rep.coalescedDelivered)
	fmt.Fprintf(out, "  delivery latency (%d samples): min=%.2fms p50=%.2fms p95=%.2fms max=%.2fms\n",
		len(rep.latencies),
		float64(rep.minLatency)/float64(time.Millisecond),
		float64(rep.p50)/float64(time.Millisecond),
		float64(rep.p95)/float64(time.Millisecond),
		float64(rep.maxLatency)/float64(time.Millisecond),
	)

	return rep, nil
}

func isIgnoredPath(p string) bool {
	slash := filepath.ToSlash(p)
	if strings.Contains(slash, "/.git/") || strings.HasSuffix(slash, "/.git") {
		return true
	}
	if strings.Contains(slash, "/build/") || strings.HasSuffix(slash, "/build") {
		return true
	}
	return strings.HasSuffix(slash, ".tmp")
}

func relOrBase(root, p string) string {
	if rel, err := filepath.Rel(root, p); err == nil {
		return rel
	}
	return filepath.Base(p)
}

func percentile(values []time.Duration, q float64) time.Duration {
	if len(values) == 0 {
		return 0
	}
	cp := slices.Clone(values)
	slices.Sort(cp)
	idx := int(math.Ceil(q*float64(len(cp)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}
