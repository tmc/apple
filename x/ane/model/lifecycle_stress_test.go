//go:build darwin

package model

import (
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/ebitengine/purego"
	xane "github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/mil"
)

var (
	testCFOnce      sync.Once
	testCFRetainFn  func(uintptr) uintptr
	testCFReleaseFn func(uintptr)
	testCFCountFn   func(uintptr) int
)

func initTestCF() {
	testCFOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&testCFRetainFn, lib, "CFRetain")
		purego.RegisterLibFunc(&testCFReleaseFn, lib, "CFRelease")
		purego.RegisterLibFunc(&testCFCountFn, lib, "CFGetRetainCount")
	})
}

func requireANE(t *testing.T) {
	t.Helper()
	info, err := xane.Probe()
	if errors.Is(err, xane.ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatalf("probe ANE: %v", err)
	}
	if !info.HasANE {
		t.Skip("no ANE available")
	}
}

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

// TestSharedMILLifecycleNoSurfaceLeak verifies that closing a SharedModel
// kernel releases its cloned IOSurfaces (catching the pre-fix leak where
// sharedMILHandle.close nilled h.inputs/h.outputs without CFRelease) and that
// repeated compile/eval/close cycles + error paths leave zero orphaned staging
// directories.
func TestSharedMILLifecycleNoSurfaceLeak(t *testing.T) {
	requireANE(t)
	initTestCF()
	if testCFRetainFn == nil || testCFReleaseFn == nil || testCFCountFn == nil {
		t.Skip("CoreFoundation retain-count symbols unavailable")
	}

	blob, err := mil.BuildIdentityWeightBlob(4)
	if err != nil {
		t.Fatal(err)
	}
	milText := mil.GenIdentity(4, 5)

	// Warm the shared MIL program cache with one initial kernel so subsequent
	// cycles measure cloned handle surface allocation and release directly.
	warm, err := Compile(CompileOptions{
		MILText:     milText,
		WeightBlob:  blob,
		SharedModel: true,
	})
	if err != nil {
		t.Fatalf("warm Compile: %v", err)
	}
	warm.Close()

	beforeDirs := countStagingDirs(t)

	cycles := 20
	if testing.Short() {
		cycles = 6
	}

	for i := range cycles {
		k, err := Compile(CompileOptions{
			MILText:     milText,
			WeightBlob:  blob,
			SharedModel: true,
		})
		if err != nil {
			t.Fatalf("cycle %d Compile: %v", i, err)
		}

		inSurf := uintptr(k.InputSurface(0))
		outSurf := uintptr(k.OutputSurface(0))
		if inSurf == 0 || outSurf == 0 {
			k.Close()
			t.Fatalf("cycle %d: expected non-zero input/output surfaces", i)
		}

		// Take a temporary +1 test reference on both surfaces so we can safely
		// observe the retain count drop after Close without UAF.
		testCFRetainFn(inSurf)
		testCFRetainFn(outSurf)
		beforeInRC := testCFCountFn(inSurf)
		beforeOutRC := testCFCountFn(outSurf)

		in := make([]float32, 4*5)
		for j := range in {
			in[j] = float32(j+1) * 0.25
		}
		if err := k.WriteInputF32(0, in); err != nil {
			testCFReleaseFn(inSurf)
			testCFReleaseFn(outSurf)
			k.Close()
			t.Fatalf("cycle %d WriteInputF32: %v", i, err)
		}
		if err := k.Eval(); err != nil {
			testCFReleaseFn(inSurf)
			testCFReleaseFn(outSurf)
			k.Close()
			t.Fatalf("cycle %d Eval: %v", i, err)
		}

		k.Close()
		// Second Close must be idempotent.
		k.Close()

		afterInRC := testCFCountFn(inSurf)
		afterOutRC := testCFCountFn(outSurf)
		testCFReleaseFn(inSurf)
		testCFReleaseFn(outSurf)

		if afterInRC >= beforeInRC {
			t.Fatalf("cycle %d: input IOSurface leaked on Close (retain count before=%d after=%d)", i, beforeInRC, afterInRC)
		}
		if afterOutRC >= beforeOutRC {
			t.Fatalf("cycle %d: output IOSurface leaked on Close (retain count before=%d after=%d)", i, beforeOutRC, afterOutRC)
		}
	}

	// Failed compile on SharedModel path must not leak staging directories.
	if _, err := Compile(CompileOptions{
		MILText:     "program(1.3) { broken_mil !!! }",
		SharedModel: true,
	}); err == nil {
		t.Fatal("invalid MIL unexpectedly compiled")
	}

	if got := countStagingDirs(t) - beforeDirs; got != 0 {
		t.Fatalf("leaked %d staging dirs", got)
	}
}
