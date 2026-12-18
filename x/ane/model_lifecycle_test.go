//go:build darwin

package ane

import (
	"os"
	"strings"
	"testing"

	"github.com/tmc/apple/x/ane/mil"
)

// compileIdentity compiles a small identity model with the given channel count.
func compileIdentity(t *testing.T, c *Client, ch, spatial int) (*Model, error) {
	t.Helper()
	blob, err := mil.BuildIdentityWeightBlob(ch)
	if err != nil {
		t.Fatal(err)
	}
	return c.Compile(CompileOptions{
		ModelType:  ModelTypeMIL,
		MILText:    []byte(mil.GenIdentity(ch, spatial)),
		WeightBlob: blob,
	})
}

// lifecycleIdentityShape returns a verified cross-chip (ch, spatial) pair for
// long FP32 identity lifecycle tests. Keeping ch >= 2 avoids the macOS 15 / M3
// ANE compiler rejection of ch=1 FP32 identity convolutions at spatial widths 9
// and 10, while still varying shapes across iterations.
func lifecycleIdentityShape(i, spatialMod int) (ch, spatial int) {
	ch = 2 + i%7
	if spatialMod > 0 {
		return ch, 1 + i%spatialMod
	}
	return ch, 1 + i
}

// TestCompileCloseDoesNotAccumulate compiles and closes far more models than the
// device holds live at once. Before compile ran under an autorelease pool, the
// ANE objects survived Close and held their program instances, so the sixteenth
// compile in a process failed with 0x50004 no matter how promptly callers closed.
func TestCompileCloseDoesNotAccumulate(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	const n = 40 // comfortably past the device's ~15 live program instances
	for i := range n {
		ch, sp := lifecycleIdentityShape(i, 0)
		m, err := compileIdentity(t, c, ch, sp)
		if err != nil {
			t.Fatalf("compile %d of %d (ch=%d, sp=%d): %v", i+1, n, ch, sp, err)
		}
		if err := m.Close(); err != nil {
			t.Fatalf("close %d of %d: %v", i+1, n, err)
		}
	}
}

// TestIdentityShapeSupport verifies cross-chip supported identity shapes
// separately from long lifecycle tests, including widths 9 and 10 under ch=2
// FP32 and ch=1 FP16 (both of which compile and evaluate cleanly on M3/macOS 15
// and M4/macOS 27).
func TestIdentityShapeSupport(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	cases := []struct {
		name    string
		ch, sp  int
		fp16IO  bool
	}{
		{"fp32_ch2_w8", 2, 8, false},
		{"fp32_ch2_w9", 2, 9, false},
		{"fp32_ch2_w10", 2, 10, false},
		{"fp32_ch2_w11", 2, 11, false},
		{"fp32_ch2_w16", 2, 16, false},
		{"fp16_ch1_w9", 1, 9, true},
		{"fp16_ch1_w10", 1, 10, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			blob, err := mil.BuildIdentityWeightBlob(tc.ch)
			if err != nil {
				t.Fatal(err)
			}
			milText := mil.GenIdentity(tc.ch, tc.sp)
			if tc.fp16IO {
				milText = mil.GenIdentityFP16IO(tc.ch, tc.sp)
			}
			m, err := c.Compile(CompileOptions{
				ModelType:  ModelTypeMIL,
				MILText:    []byte(milText),
				WeightBlob: blob,
			})
			if err != nil {
				t.Fatalf("compile: %v", err)
			}
			defer m.Close()

			in := make([]float32, tc.ch*tc.sp)
			for i := range in {
				in[i] = float32(i + 1)
			}
			got := make([]float32, len(in))
			if tc.fp16IO {
				err = m.WriteInputFP16(0, in)
			} else {
				err = m.WriteInputF32(0, in)
			}
			if err != nil {
				t.Fatalf("write: %v", err)
			}
			if err := m.Eval(); err != nil {
				t.Fatalf("eval: %v", err)
			}
			if tc.fp16IO {
				err = m.ReadOutputFP16(0, got)
			} else {
				err = m.ReadOutputF32(0, got)
			}
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			if !equalFP16(got, in) {
				t.Errorf("output mismatch: got %v, want %v", got, in)
			}
		})
	}
}

// TestCloseRemovesStagingDir checks that the directory compile writes for the
// Espresso IR translator lives exactly as long as the model does.
func TestCloseRemovesStagingDir(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	m, err := compileIdentity(t, c, 4, 1)
	if err != nil {
		t.Fatal(err)
	}
	if m.tmpDir == "" {
		t.Fatal("model has no staging directory")
	}
	if _, err := os.Stat(m.tmpDir); err != nil {
		t.Errorf("staging dir absent while the model is live: %v", err)
	}
	dir := m.tmpDir
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("staging dir survived Close: %v", err)
	}
}

// TestFailedCompileRemovesStagingDir checks the path that orphaned directories:
// compile writes the staging directory before the load that fails, and a failed
// load returns no Model, so nothing downstream would ever remove it.
func TestFailedCompileRemovesStagingDir(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	// Hold models open until a load fails, then count what compile left behind.
	before := countStagingDirs(t)
	var open []*Model
	defer func() {
		for _, m := range open {
			m.Close()
		}
	}()
	for i := range 64 {
		ch, sp := lifecycleIdentityShape(i, 0)
		m, err := compileIdentity(t, c, ch, sp)
		if err != nil {
			if got := countStagingDirs(t) - before; got != len(open) {
				t.Errorf("after a failed compile: %d staging dirs, want %d (one per live model)", got, len(open))
			}
			return
		}
		open = append(open, m)
	}
	t.Skip("device accepted 64 live models; no failed load to observe")
}

// countStagingDirs counts compile staging directories in the temp directory.
// They are named for the model's hex identifier: three underscore-separated
// SHA-256 digests.
func countStagingDirs(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() && isStagingDirName(e.Name()) {
			n++
		}
	}
	return n
}

func isStagingDirName(name string) bool {
	parts := strings.Split(name, "_")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if len(p) != 64 || strings.TrimLeft(p, "0123456789ABCDEF") != "" {
			return false
		}
	}
	return true
}
