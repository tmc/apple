//go:build darwin

package ane_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/tmc/apple/x/ane"
)

func TestExampleANESmoke(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping examples/ane runtime smoke in -short mode")
	}
	if info, err := ane.Probe(); err != nil || !info.HasANE {
		t.Skip("no ANE hardware available")
	}

	cases := []struct {
		name string
		pkg  string
		args []string
	}{
		{
			name: "e5rtdispatch_ane",
			pkg:  "./e5rtdispatch",
			args: []string{"-in", "16", "-out", "16", "-spatial", "8", "-iters", "2", "-device", "ane"},
		},
		{
			name: "e5rtdispatch_cpu",
			pkg:  "./e5rtdispatch",
			args: []string{"-in", "16", "-out", "16", "-spatial", "8", "-iters", "2", "-device", "cpu"},
		},
		{
			name: "espressoe5rtdispatch_ane",
			pkg:  "./espressoe5rtdispatch",
			args: []string{"-in", "16", "-out", "16", "-spatial", "8", "-iters", "2", "-device", "ane"},
		},
		{
			name: "bundlereuse",
			pkg:  "./bundlereuse",
			args: []string{"-inch", "16", "-outch", "16", "-spatial", "8"},
		},
		{
			name: "statecache",
			pkg:  "./statecache",
			args: []string{"-chan", "4", "-dim", "4", "-steps", "3"},
		},
		{
			name: "pipelinelogits",
			pkg:  "./pipelinelogits",
			args: nil,
		},
		{
			name: "modelchain",
			pkg:  "./modelchain",
			args: nil,
		},
	}

	binDir := t.TempDir()
	built := make(map[string]string, len(cases))

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bin, ok := built[tc.pkg]
			if !ok {
				bin = filepath.Join(binDir, filepath.Base(tc.pkg))
				ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
				defer cancel()
				buildCmd := exec.CommandContext(ctx, "go", "build", "-o", bin, tc.pkg)
				if out, err := buildCmd.CombinedOutput(); err != nil {
					t.Fatalf("go build %s: %v\n%s", tc.pkg, err, out)
				}
				built[tc.pkg] = bin
			}

			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, bin, tc.args...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s %v failed: %v\n%s", tc.pkg, tc.args, err, out)
			}
		})
	}
}
