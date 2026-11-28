//go:build darwin

// Command fsevents watches a directory with Apple's journal-backed FSEvents
// service via x/fswatch and prints each file-level event as it arrives.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/tmc/apple/x/fswatch"
)

func main() {
	path := flag.String("path", ".", "directory to watch")
	duration := flag.Duration("duration", 10*time.Second, "watch duration")
	latency := flag.Duration("latency", 250*time.Millisecond, "FSEvents coalescing latency")
	ignoreGit := flag.Bool("ignore-git", true, "ignore .git paths")
	flag.Parse()

	if *duration <= 0 {
		fmt.Fprintln(os.Stderr, "fsevents: duration must be positive")
		os.Exit(2)
	}
	abs, err := filepath.Abs(*path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fsevents: %v\n", err)
		os.Exit(1)
	}

	sigCtx, stopSig := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSig()
	ctx, cancel := context.WithTimeout(sigCtx, *duration)
	defer cancel()

	w, err := fswatch.Watch(ctx, []string{abs}, fswatch.Options{
		Latency:      *latency,
		FileEvents:   true,
		IgnoreDotGit: *ignoreGit,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "fsevents: %v\n", err)
		os.Exit(1)
	}
	defer w.Close()

	for batch := range w.Events() {
		for _, ev := range batch {
			fmt.Printf("id=%d flags=%s path=%s\n", ev.EventID, ev.Flags, ev.Path)
		}
	}
}
