//go:build darwin

// Command apfs-cow-timemachine watches a directory with macOS FSEvents and
// captures instant APFS clonefile(2) Copy-on-Write snapshots, Apple LZFSE
// compressed diffs, and a binary-plist manifest without cgo or sudo.
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/tmc/apple/x/apfs"
	"github.com/tmc/apple/x/compression"
	"github.com/tmc/apple/x/fswatch"
	"github.com/tmc/apple/x/plist"
)

type Manifest struct {
	Root      string     `plist:"root"`
	Snapshots []SnapMeta `plist:"snapshots"`
}

type SnapMeta struct {
	ID          int    `plist:"id"`
	RelPath     string `plist:"rel_path"`
	ClonePath   string `plist:"clone_path"`
	FileBytes   int64  `plist:"file_bytes"`
	RawDiff     int    `plist:"raw_diff_bytes"`
	LZFSEDiff   int    `plist:"lzfse_diff_bytes"`
	CloneMicros int64  `plist:"clone_us"`
}

type store struct {
	mu            sync.Mutex
	root, metaDir string
	manifest      Manifest
	lastData      map[string][]byte
	onSnap        func(SnapMeta)
}

func main() {
	dir := flag.String("dir", "", "directory to watch live (empty runs -demo)")
	demo := flag.Bool("demo", false, "run self-contained temp-workspace demo")
	flag.Parse()
	if *demo || *dir == "" {
		runDemo()
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	st := newStore(*dir, func(m SnapMeta) {
		fmt.Printf("[snap #%02d] %-20s size=%dB clone=%dµs lzfse=%dB (raw %dB)\n",
			m.ID, m.RelPath, m.FileBytes, m.CloneMicros, m.LZFSEDiff, m.RawDiff)
	})
	w, done := startWatch(ctx, st)
	fmt.Printf("apfs-cow-timemachine: watching %s (Ctrl-C to stop)\n", st.root)
	<-ctx.Done()
	_ = w.Close()
	<-done
}

func must(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "apfs-cow-timemachine: %v\n", err)
		os.Exit(1)
	}
}

func ok[T any](v T, err error) T { must(err); return v }

func newStore(root string, onSnap func(SnapMeta)) *store {
	resolved := ok(filepath.EvalSymlinks(root))
	metaDir := filepath.Join(resolved, ".timemachine")
	must(os.MkdirAll(filepath.Join(metaDir, "snaps"), 0o755))
	must(os.MkdirAll(filepath.Join(metaDir, "diffs"), 0o755))
	return &store{root: resolved, metaDir: metaDir, manifest: Manifest{Root: resolved}, lastData: map[string][]byte{}, onSnap: onSnap}
}

func (s *store) capture(absPath string) {
	rel, err := filepath.Rel(s.root, absPath)
	info, statErr := os.Stat(absPath)
	if err != nil || statErr != nil || info.IsDir() || strings.HasPrefix(rel, "..") || strings.HasPrefix(rel, ".timemachine") {
		return
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if prev, found := s.lastData[rel]; found && bytes.Equal(prev, data) {
		return
	}
	id := len(s.manifest.Snapshots) + 1
	safe := strings.ReplaceAll(rel, string(filepath.Separator), "_")
	clonePath := filepath.Join(s.metaDir, "snaps", fmt.Sprintf("%03d-%s", id, safe))
	diffPath := filepath.Join(s.metaDir, "diffs", fmt.Sprintf("%03d-%s.lzfse", id, safe))
	t0 := time.Now()
	must(apfs.CloneFile(absPath, clonePath, apfs.WithNoOwnerCopy()))
	cloneUs := time.Since(t0).Microseconds()
	rawDiff := lineDiff(s.lastData[rel], data)
	enc := ok(compression.Encode(compression.LZFSE, rawDiff))
	must(os.WriteFile(diffPath, enc, 0o644))
	snap := SnapMeta{id, rel, clonePath, info.Size(), len(rawDiff), len(enc), cloneUs}
	s.manifest.Snapshots = append(s.manifest.Snapshots, snap)
	s.lastData[rel] = data
	must(os.WriteFile(filepath.Join(s.metaDir, "manifest.plist"), ok(plist.Marshal(s.manifest, plist.FormatBinary)), 0o644))
	if s.onSnap != nil {
		s.onSnap(snap)
	}
}

func (s *store) restore(snap SnapMeta) time.Duration {
	dst, tmp := filepath.Join(s.root, snap.RelPath), filepath.Join(s.root, snap.RelPath+".tm-restore")
	_ = os.Remove(tmp)
	t0 := time.Now()
	must(apfs.CloneFile(snap.ClonePath, tmp, apfs.WithNoOwnerCopy()))
	must(os.Rename(tmp, dst))
	return time.Since(t0)
}

func lineDiff(prev, curr []byte) []byte {
	if len(prev) == 0 {
		return curr
	}
	a, b := bytes.Split(prev, []byte{'\n'}), bytes.Split(curr, []byte{'\n'})
	var buf bytes.Buffer
	for i := 0; i < min(len(a), len(b)); i++ {
		if !bytes.Equal(a[i], b[i]) {
			fmt.Fprintf(&buf, "-%d:%s\n+%d:%s\n", i+1, a[i], i+1, b[i])
		}
	}
	return buf.Bytes()
}

func startWatch(ctx context.Context, st *store) (*fswatch.Watcher, <-chan struct{}) {
	w := ok(fswatch.Watch(ctx, []string{st.root}, fswatch.Options{
		Latency: 25 * time.Millisecond, Debounce: 30 * time.Millisecond,
		FileEvents: true, IgnoreDotGit: true, Ignore: []string{".timemachine/", ".timemachine", "*.tm-restore"},
	}))
	done := make(chan struct{})
	go func() {
		defer close(done)
		for batch := range w.Events() {
			for _, ev := range batch {
				if !ev.Flags.Has(fswatch.Removed) && !ev.Flags.Has(fswatch.IsDir) {
					st.capture(ev.Path)
				}
			}
		}
	}()
	return w, done
}

func runDemo() {
	tmp := ok(os.MkdirTemp("", "apfs-cow-timemachine-*"))
	defer os.RemoveAll(tmp)
	snaps := make(chan SnapMeta, 8)
	st := newStore(tmp, func(m SnapMeta) { snaps <- m })
	ctx, cancel := context.WithCancel(context.Background())
	w, done := startWatch(ctx, st)
	fmt.Printf("apfs-cow-timemachine (demo workspace: %s)\n", st.root)
	base := strings.Repeat("layer.weight.quant=int4 block_size=64 device=apple_silicon\n", 4096)
	target := filepath.Join(st.root, "model.conf")
	edits := []string{base + strings.Repeat("schedule.step=v1 lr=0.0010\n", 40), base + strings.Repeat("schedule.step=v2 lr=0.0005\n", 40), base + strings.Repeat("schedule.step=v3 lr=0.0001\n", 40)}
	var captured []SnapMeta
	for i, body := range edits {
		must(os.WriteFile(target, []byte(body), 0o644))
		select {
		case m := <-snaps:
			captured = append(captured, m)
			fmt.Printf("  [save #%d -> FSEvents] snap #%02d: size=%d KiB | clonefile=%4dµs | diff=%dB -> LZFSE %dB (%.1fx)\n",
				i+1, m.ID, m.FileBytes/1024, m.CloneMicros, m.RawDiff, m.LZFSEDiff, float64(m.RawDiff)/float64(max(m.LZFSEDiff, 1)))
		case <-time.After(3 * time.Second):
			must(fmt.Errorf("timed out waiting for FSEvents snapshot #%d", i+1))
		}
	}
	cancel()
	_ = w.Close()
	<-done
	raw := ok(os.ReadFile(filepath.Join(st.metaDir, "manifest.plist")))
	var parsed Manifest
	format := ok(plist.Unmarshal(raw, &parsed))
	dur := st.restore(captured[0])
	fmt.Printf("  [manifest] binary plist=%dB (format=binary:%v, %d snapshots verified)\n  [restore ] snap #01 restored via APFS CoW in %dµs (byte-identical to v1: %v)\n",
		len(raw), format == plist.FormatBinary, len(parsed.Snapshots), dur.Microseconds(), string(ok(os.ReadFile(target))) == edits[0])
}
