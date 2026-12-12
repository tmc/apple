//go:build darwin

package fswatch

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/tmc/apple/coreservices"
)

func TestFlagsStringAndHas(t *testing.T) {
	tests := []struct {
		name  string
		flags Flags
		want  string
	}{
		{name: "none", flags: 0, want: "None"},
		{name: "created file", flags: Created | IsFile, want: "Created|IsFile"},
		{name: "all", flags: Created | Modified | Removed | Renamed | IsFile | IsDir | MustScanSubDirs, want: "Created|Modified|Removed|Renamed|IsFile|IsDir|MustScanSubDirs"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.flags.String(); got != tc.want {
				t.Fatalf("String() = %q, want %q", got, tc.want)
			}
		})
	}

	f := Created | Modified | IsFile
	if !f.Has(Created) || !f.Has(Created|IsFile) {
		t.Fatalf("Has returned false for set flags")
	}
	if f.Has(Removed) || f.Has(0) {
		t.Fatalf("Has returned true for unset/zero flags")
	}
}

func TestFlagsFromRaw(t *testing.T) {
	raw := uint32(coreservices.KFSEventStreamEventFlagItemCreated) |
		uint32(coreservices.KFSEventStreamEventFlagItemModified) |
		uint32(coreservices.KFSEventStreamEventFlagItemIsFile) |
		uint32(coreservices.KFSEventStreamEventFlagMustScanSubDirs)
	got := flagsFromRaw(raw)
	want := Created | Modified | IsFile | MustScanSubDirs
	if got != want {
		t.Fatalf("flagsFromRaw(0x%x) = %s, want %s", raw, got, want)
	}
}

func TestIgnoreMatcher(t *testing.T) {
	m := newIgnoreMatcher(
		[]string{"/workspace"},
		[]string{
			"# comment",
			"",
			"build/",
			"*.tmp",
			"**.bak",
			"!keep**.bak",
			"!keep.tmp",
			"/rootonly.log",
			"**/generated/*.go",
			"node_modules",
		},
		true,
	)

	tests := []struct {
		path string
		want bool
	}{
		{"/workspace/.git", true},
		{"/workspace/.git/HEAD", true},
		{"/workspace/sub/.git/index", true},
		{"/workspace/build/app.o", true},
		{"/workspace/sub/build/out.bin", true},
		{"/workspace/foo.tmp", true},
		{"/workspace/sub/foo.bak", true},
		{"/workspace/sub/keep1.bak", false},
		{"/workspace/keep.tmp", false},
		{"/workspace/rootonly.log", true},
		{"/workspace/sub/rootonly.log", false},
		{"/workspace/pkg/generated/api.go", true},
		{"/workspace/node_modules/pkg/index.js", true},
		{"/workspace/src/main.go", false},
		{"/workspace/kernels/matmul.metal", false},
	}

	for _, tc := range tests {
		if got := m.shouldIgnore(tc.path); got != tc.want {
			t.Errorf("shouldIgnore(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestCoalesceEvents(t *testing.T) {
	t0 := time.Now()
	t1 := t0.Add(10 * time.Millisecond)
	t2 := t0.Add(20 * time.Millisecond)

	got := coalesceEvents([]Event{
		{Path: "/a", Flags: Created | IsFile, EventID: 10, Time: t0},
		{Path: "/b", Flags: Modified | IsFile, EventID: 11, Time: t1},
		{Path: "/a", Flags: Modified | IsFile, EventID: 12, Time: t2},
	})
	if len(got) != 2 {
		t.Fatalf("len(coalesceEvents) = %d, want 2", len(got))
	}
	if got[0].Path != "/a" || got[0].Flags != (Created|Modified|IsFile) || got[0].EventID != 12 || !got[0].Time.Equal(t2) {
		t.Fatalf("got[0] = %+v, want coalesced /a", got[0])
	}
	if got[1].Path != "/b" || got[1].EventID != 11 {
		t.Fatalf("got[1] = %+v, want /b", got[1])
	}
}

func TestWatchValidation(t *testing.T) {
	if _, err := Watch(nil, []string{"."}, Options{}); err == nil {
		t.Fatal("expected error for nil context")
	}
	if _, err := Watch(context.Background(), nil, Options{}); err == nil {
		t.Fatal("expected error for empty paths")
	}
	if _, err := Watch(context.Background(), []string{""}, Options{}); err == nil {
		t.Fatal("expected error for empty path entry")
	}
	if _, err := Watch(context.Background(), []string{"."}, Options{Latency: -time.Millisecond}); err == nil {
		t.Fatal("expected error for negative latency")
	}
	if _, err := Watch(context.Background(), []string{"."}, Options{Debounce: -time.Millisecond}); err == nil {
		t.Fatal("expected error for negative debounce")
	}
}

func TestWatchLiveEventsAndIgnore(t *testing.T) {
	rawDir := t.TempDir()
	dir, err := filepath.EvalSymlinks(rawDir)
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "build"), 0o755); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	w, err := Watch(ctx, []string{dir}, Options{
		Latency:      20 * time.Millisecond,
		Debounce:     40 * time.Millisecond,
		FileEvents:   true,
		IgnoreDotGit: true,
		Ignore:       []string{"build/", "*.tmp"},
	})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	defer w.Close()

	// Give FSEvents a brief moment to settle after start.
	time.Sleep(50 * time.Millisecond)

	// Ignored writes.
	if err := os.WriteFile(filepath.Join(dir, ".git", "index"), []byte("git"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "build", "out.o"), []byte("obj"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "scratch.tmp"), []byte("tmp"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Tracked create, modify, rename, delete.
	hello := filepath.Join(dir, "hello.go")
	if err := os.WriteFile(hello, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hello, []byte("package main\n// edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	renamed := filepath.Join(dir, "hello2.go")
	if err := os.Rename(hello, renamed); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(renamed); err != nil {
		t.Fatal(err)
	}

	seen := make(map[string]Flags)
	deadline := time.After(4 * time.Second)
	for {
		if _, ok1 := seen[hello]; ok1 {
			if _, ok2 := seen[renamed]; ok2 {
				break
			}
		}
		select {
		case batch, ok := <-w.Events():
			if !ok {
				t.Fatalf("events channel closed early; seen=%v", seen)
			}
			for _, ev := range batch {
				if filepath.Base(ev.Path) == "index" || filepath.Base(ev.Path) == "out.o" || filepath.Base(ev.Path) == "scratch.tmp" {
					t.Fatalf("received ignored event: %+v", ev)
				}
				seen[ev.Path] |= ev.Flags
			}
		case <-deadline:
			t.Fatalf("timed out waiting for events; seen=%v", seen)
		}
	}

	if seen[hello] == 0 {
		t.Fatalf("expected non-zero flags for %s", hello)
	}
	if seen[renamed] == 0 {
		t.Fatalf("expected non-zero flags for %s", renamed)
	}
}

func TestWatchDebounceCoalescing(t *testing.T) {
	rawDir := t.TempDir()
	dir, err := filepath.EvalSymlinks(rawDir)
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	w, err := Watch(ctx, []string{dir}, Options{
		Latency:    10 * time.Millisecond,
		Debounce:   150 * time.Millisecond,
		FileEvents: true,
	})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	defer w.Close()

	time.Sleep(50 * time.Millisecond)

	target := filepath.Join(dir, "kernel.metal")
	for i := 0; i < 10; i++ {
		if err := os.WriteFile(target, []byte("kernel void k() {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var delivered int
	timeout := time.After(3 * time.Second)
	for delivered == 0 {
		select {
		case batch, ok := <-w.Events():
			if !ok {
				t.Fatal("events channel closed early")
			}
			for _, ev := range batch {
				if ev.Path == target {
					delivered++
				}
			}
		case <-timeout:
			t.Fatal("timed out waiting for coalesced event")
		}
	}
	if delivered > 2 {
		t.Fatalf("expected 10 rapid writes to coalesce into <=2 deliveries, got %d", delivered)
	}
}

func TestWatchCloseIdempotentAndConcurrent(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	w, err := Watch(ctx, []string{dir}, Options{
		Latency:    10 * time.Millisecond,
		FileEvents: true,
	})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = w.Close()
		}()
	}
	wg.Wait()

	// Channel must be closed after Close returns.
	select {
	case _, ok := <-w.Events():
		if ok {
			// Drain any buffered event and ensure channel closes.
			for range w.Events() {
			}
		}
	case <-time.After(time.Second):
		t.Fatal("Events channel did not close after Close")
	}
}

func TestWatchContextCancel(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())

	w, err := Watch(ctx, []string{dir}, Options{
		Latency:    10 * time.Millisecond,
		FileEvents: true,
	})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}

	cancel()
	select {
	case _, ok := <-w.Events():
		if ok {
			for range w.Events() {
			}
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Events channel did not close after context cancel")
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close after cancel: %v", err)
	}
}
