//go:build darwin

package unifiedtrace

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// WriteBundle writes a self-contained diagnostic bundle to dir:
//   - trace.out: raw Go execution trace bytes (when len(tl.RawGoTrace) > 0)
//   - timeline.json.gz: gzip-compressed compact Chrome Trace Event JSON
//   - any caller-supplied extra attachments (for example, "heap.pprof": pprof.Lookup("heap"))
//
// Each key in extra must be a clean single-element filename with no directory
// separators or path traversal. Nil io.WriterTo values in extra are skipped.
func WriteBundle(dir string, tl *Timeline, extra map[string]io.WriterTo) error {
	if dir == "" {
		return errors.New("unifiedtrace: empty bundle directory")
	}
	if tl == nil {
		return errors.New("unifiedtrace: nil timeline")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("unifiedtrace: create bundle dir: %w", err)
	}

	if len(tl.RawGoTrace) > 0 {
		tracePath := filepath.Join(dir, "trace.out")
		if err := os.WriteFile(tracePath, tl.RawGoTrace, 0o644); err != nil {
			return fmt.Errorf("unifiedtrace: write trace.out: %w", err)
		}
	}

	timelinePath := filepath.Join(dir, "timeline.json.gz")
	if err := writeTimelineGZ(timelinePath, tl); err != nil {
		return err
	}

	if len(extra) > 0 {
		names := make([]string, 0, len(extra))
		for name := range extra {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			wt := extra[name]
			if wt == nil {
				continue
			}
			if name == "" || name == "." || name == ".." ||
				strings.ContainsAny(name, `/\`) || filepath.Base(name) != name {
				return fmt.Errorf("unifiedtrace: invalid bundle attachment name %q", name)
			}
			if err := writeAttachment(filepath.Join(dir, name), wt); err != nil {
				return fmt.Errorf("unifiedtrace: write attachment %q: %w", name, err)
			}
		}
	}

	return nil
}

func writeTimelineGZ(path string, tl *Timeline) (retErr error) {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("unifiedtrace: create timeline.json.gz: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && retErr == nil {
			retErr = fmt.Errorf("unifiedtrace: close timeline.json.gz: %w", cerr)
		}
	}()

	gz := gzip.NewWriter(f)
	if err := tl.WriteChromeTrace(gz); err != nil {
		_ = gz.Close()
		return err
	}
	if err := gz.Close(); err != nil {
		return fmt.Errorf("unifiedtrace: finalize timeline.json.gz: %w", err)
	}
	return nil
}

func writeAttachment(path string, wt io.WriterTo) (retErr error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()
	_, err = wt.WriteTo(f)
	return err
}
