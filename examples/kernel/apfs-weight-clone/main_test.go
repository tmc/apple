//go:build darwin

package main

import (
	"errors"
	"testing"

	"github.com/tmc/apple/x/apfs"
)

func TestCoWCloneAndStreaming(t *testing.T) {
	dir := t.TempDir()
	rep, err := runBenchmark(dir, 16<<20, 4<<20)
	if err != nil {
		if errors.Is(err, apfs.ErrUnsupported) {
			t.Skipf("APFS clonefile unsupported on temp dir: %v", err)
		}
		t.Fatalf("runBenchmark: %v", err)
	}
	if !rep.CoWIsolationOK {
		t.Fatal("expected CoW isolation check to pass")
	}
	if rep.DefaultChecksum != rep.NoCacheChecksum || rep.DefaultChecksum != rep.MappedChecksum {
		t.Fatalf("streaming checksum mismatch: default=%x nocache=%x mapped=%x",
			rep.DefaultChecksum, rep.NoCacheChecksum, rep.MappedChecksum)
	}
	t.Logf("16 MiB: clone=%v copy=%v | stream default=%v nocache=%v mapped=%v",
		rep.CloneDuration, rep.CopyDuration,
		rep.DefaultStreamDur, rep.NoCacheStreamDur, rep.MappedStreamDur)
}
