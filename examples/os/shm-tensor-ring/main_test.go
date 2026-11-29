//go:build darwin

package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSHMTensorRingEndToEnd(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "shm-tensor-ring")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Env = append(build.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}

	run := exec.Command(bin, "-count=10000", "-warmup=50", "-bench-samples=500")
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("shm-tensor-ring failed: %v\n%s", err, out)
	}
	text := string(out)
	t.Logf("\n%s", text)

	for _, want := range []string{
		"sent=10000 received=10000 drops=0",
		"ETIMEDOUT=true",
		"x/ossync Shared mmap",
		"POSIX pipe baseline",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("output missing %q", want)
		}
	}
}
