//go:build darwin

package ane

import (
	"errors"
	"os"
	"testing"
)

func TestCompileRejectsBadMILBeforeStaging(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	var c Client
	opts := CompileOptions{MILText: []byte{0xff}}
	if _, err := c.Compile(opts); !errors.Is(err, ErrInvalidMIL) {
		t.Fatalf("Compile: %v, want %v", err, ErrInvalidMIL)
	}
	if _, _, err := c.CompileWithStats(opts); !errors.Is(err, ErrInvalidMIL) {
		t.Fatalf("CompileWithStats: %v, want %v", err, ErrInvalidMIL)
	}
	if got := c.CompileCount(); got != 0 {
		t.Fatalf("CompileCount = %d, want 0", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("staging directory contains %v, err %v", entries, err)
	}
}
