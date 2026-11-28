package gpureplay

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAvailable(t *testing.T) {
	err := Available()
	if err != nil {
		t.Logf("MTLReplayer is not available on this machine: %v", err)
	}
}

func TestReplayValidation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_, err := Replay(ctx, "/nonexistent/path.gputrace", Options{})
	if err == nil {
		t.Errorf("expected error for nonexistent capture path")
	}
}

func TestReplayPreservesCallerOutputDirectory(t *testing.T) {
	dir := t.TempDir()
	captureDir := filepath.Join(dir, "sample.gputrace")
	if err := os.MkdirAll(captureDir, 0o755); err != nil {
		t.Fatal(err)
	}
	callerOut := filepath.Join(dir, "caller-out")
	if err := os.MkdirAll(callerOut, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(callerOut, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("precious"), 0o644); err != nil {
		t.Fatal(err)
	}

	fakeReplayer := filepath.Join(dir, "fake-replayer.sh")
	script := "#!/bin/sh\necho 'kernel: matmul duration=250us'\necho 'dispatch: unnamed_op'\n"
	if err := os.WriteFile(fakeReplayer, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	prev := replayerPath
	replayerPath = fakeReplayer
	t.Cleanup(func() { replayerPath = prev })

	report, err := Replay(context.Background(), captureDir, Options{
		OutputDirectory: callerOut,
		KeepRawPayload:  false,
	})
	if err != nil {
		t.Fatalf("Replay: %v", err)
	}
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("caller OutputDirectory sentinel was deleted: %v", err)
	}
	if report.RawOutputPath != callerOut {
		t.Errorf("RawOutputPath = %q, want %q", report.RawOutputPath, callerOut)
	}
	if len(report.KernelTimings) != 2 {
		t.Fatalf("len(KernelTimings) = %d, want 2", len(report.KernelTimings))
	}
	if got := report.KernelTimings[0].Duration; got != 250*time.Microsecond {
		t.Errorf("KernelTimings[0].Duration = %v, want 250us", got)
	}
	if got := report.KernelTimings[1].Duration; got != 0 {
		t.Errorf("KernelTimings[1].Duration = %v, want 0 (unmeasured, not fabricated)", got)
	}
	if report.TotalGPUActiveTime != 250*time.Microsecond {
		t.Errorf("TotalGPUActiveTime = %v, want 250us", report.TotalGPUActiveTime)
	}
}
