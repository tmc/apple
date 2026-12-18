//go:build darwin

package ane

import (
	"errors"
	"testing"

	"github.com/tmc/apple/private/appleneuralengine"
	"github.com/tmc/apple/x/ane/mil"
)

// TestShareSurfaceReachesEval checks that a surface shared between two models
// is the one the second model's Eval actually reads.
//
// This is not the same as checking that ShareSurface assigned something. A
// Model's ANERequest holds ANEIOSurfaceObject wrappers built at compile time,
// so an implementation that only rewrote the Go slice would pass every
// structural check — InputSurface would report the shared surface, and the
// engine would still read the one it was compiled with. The test therefore
// looks at the numbers: the second model must produce the first model's result,
// which it can only do by having read the first model's output surface.
func TestShareSurfaceReachesEval(t *testing.T) {
	c, err := Open()
	if err != nil {
		t.Skipf("no ANE client: %v", err)
	}
	defer c.Close()

	const channels, spatial = 8, 4
	identity := func() *Model {
		t.Helper()
		blob, err := mil.BuildIdentityWeightBlob(channels)
		if err != nil {
			t.Fatal(err)
		}
		m, err := c.Compile(CompileOptions{
			ModelType:  ModelTypeMIL,
			MILText:    []byte(mil.GenIdentityFP16IO(channels, spatial)),
			WeightBlob: blob,
		})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}

	src := identity()
	defer src.Close()
	dst := identity()
	defer dst.Close()

	// Distinct, non-zero, and not equal to whatever an unwritten surface holds.
	input := make([]float32, channels*spatial)
	for i := range input {
		input[i] = float32(i) + 1
	}
	if err := src.WriteInputFP16(0, input); err != nil {
		t.Fatal(err)
	}

	// Negative control: before sharing, dst has its own untouched input, so
	// running the pair must not reproduce the input. Without this the positive
	// result below could come from dst having held the right values already.
	if err := src.Eval(); err != nil {
		t.Fatal(err)
	}
	if err := dst.Eval(); err != nil {
		t.Fatal(err)
	}
	unshared := make([]float32, len(input))
	if err := dst.ReadOutputFP16(0, unshared); err != nil {
		t.Fatal(err)
	}
	if equalFP16(unshared, input) {
		t.Fatal("the second model reproduced the input before the surfaces were shared, so this test cannot tell whether sharing did anything")
	}

	if err := ShareSurface(src, 0, dst, 0); err != nil {
		t.Fatal(err)
	}
	if dst.InputSurface(0) != src.OutputSurface(0) {
		t.Fatal("ShareSurface did not point the destination input at the source output")
	}

	if err := src.Eval(); err != nil {
		t.Fatal(err)
	}
	if err := dst.Eval(); err != nil {
		t.Fatal(err)
	}
	got := make([]float32, len(input))
	if err := dst.ReadOutputFP16(0, got); err != nil {
		t.Fatal(err)
	}
	if !equalFP16(got, input) {
		t.Errorf("after ShareSurface the second model did not read the first model's output\ngot  %v\nwant %v", got, input)
	}

	// Rebinding repeatedly must stay correct. Each call builds a fresh request
	// and hands the Model's single retain over to it; an implementation that
	// only retained would leak every request but the last, and one that
	// released the wrong one would fault here rather than merely leak.
	for i := range 8 {
		if err := ShareSurface(src, 0, dst, 0); err != nil {
			t.Fatalf("rebind %d: %v", i, err)
		}
		if err := src.Eval(); err != nil {
			t.Fatalf("rebind %d: eval src: %v", i, err)
		}
		if err := dst.Eval(); err != nil {
			t.Fatalf("rebind %d: eval dst: %v", i, err)
		}
	}
	if err := dst.ReadOutputFP16(0, got); err != nil {
		t.Fatal(err)
	}
	if !equalFP16(got, input) {
		t.Errorf("after repeated ShareSurface calls the second model no longer reads the first model's output\ngot  %v\nwant %v", got, input)
	}
}

// equalFP16 reports whether two activations agree to fp16 precision. Both
// models here are identities, so the only loss is the round trip through fp16.
func equalFP16(got, want []float32) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		diff := got[i] - want[i]
		if diff < 0 {
			diff = -diff
		}
		if diff > 0.01*abs32(want[i])+0.01 {
			return false
		}
	}
	return true
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func compileTestIdentityFP16(t *testing.T, c *Client, channels, spatial int) *Model {
	t.Helper()
	blob, err := mil.BuildIdentityWeightBlob(channels)
	if err != nil {
		t.Fatal(err)
	}
	m, err := c.Compile(CompileOptions{
		ModelType:  ModelTypeMIL,
		MILText:    []byte(mil.GenIdentityFP16IO(channels, spatial)),
		WeightBlob: blob,
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestShareSurfaceCloseOrders(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	const channels, spatial = 8, 4
	input := make([]float32, channels*spatial)
	for i := range input {
		input[i] = float32(i) + 1.5
	}

	t.Run("SrcBeforeDst", func(t *testing.T) {
		src := compileTestIdentityFP16(t, c, channels, spatial)
		dst := compileTestIdentityFP16(t, c, channels, spatial)
		defer dst.Close()

		if err := ShareSurface(src, 0, dst, 0); err != nil {
			src.Close()
			t.Fatal(err)
		}
		if err := src.WriteInputFP16(0, input); err != nil {
			src.Close()
			t.Fatal(err)
		}
		if err := src.Eval(); err != nil {
			src.Close()
			t.Fatal(err)
		}
		if err := src.Close(); err != nil {
			t.Fatalf("src.Close: %v", err)
		}

		// dst must still own a retained reference to the shared surface after src closes.
		if err := dst.Eval(); err != nil {
			t.Fatalf("dst.Eval after src.Close: %v", err)
		}
		got := make([]float32, len(input))
		if err := dst.ReadOutputFP16(0, got); err != nil {
			t.Fatalf("dst.ReadOutputFP16 after src.Close: %v", err)
		}
		if !equalFP16(got, input) {
			t.Errorf("dst output after src.Close mismatch\ngot  %v\nwant %v", got, input)
		}
		if err := dst.Close(); err != nil {
			t.Fatalf("dst.Close: %v", err)
		}
	})

	t.Run("DstBeforeSrc", func(t *testing.T) {
		src := compileTestIdentityFP16(t, c, channels, spatial)
		defer src.Close()
		dst := compileTestIdentityFP16(t, c, channels, spatial)

		if err := ShareSurface(src, 0, dst, 0); err != nil {
			dst.Close()
			t.Fatal(err)
		}
		if err := src.WriteInputFP16(0, input); err != nil {
			dst.Close()
			t.Fatal(err)
		}
		if err := src.Eval(); err != nil {
			dst.Close()
			t.Fatal(err)
		}
		if err := dst.Eval(); err != nil {
			dst.Close()
			t.Fatal(err)
		}
		if err := dst.Close(); err != nil {
			t.Fatalf("dst.Close: %v", err)
		}

		// src must still own a retained reference to its output surface after dst closes.
		updated := make([]float32, len(input))
		for i := range updated {
			updated[i] = float32(i) + 10.5
		}
		if err := src.WriteInputFP16(0, updated); err != nil {
			t.Fatalf("src.WriteInputFP16 after dst.Close: %v", err)
		}
		if err := src.Eval(); err != nil {
			t.Fatalf("src.Eval after dst.Close: %v", err)
		}
		got := make([]float32, len(updated))
		if err := src.ReadOutputFP16(0, got); err != nil {
			t.Fatalf("src.ReadOutputFP16 after dst.Close: %v", err)
		}
		if !equalFP16(got, updated) {
			t.Errorf("src output after dst.Close mismatch\ngot  %v\nwant %v", got, updated)
		}
		if err := src.Close(); err != nil {
			t.Fatalf("src.Close: %v", err)
		}
	})
}

func TestShareSurfaceDistinctSourceSwitches(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	const channels, spatial = 8, 4
	src1 := compileTestIdentityFP16(t, c, channels, spatial)
	defer src1.Close()
	src2 := compileTestIdentityFP16(t, c, channels, spatial)
	defer src2.Close()
	dst := compileTestIdentityFP16(t, c, channels, spatial)
	defer dst.Close()

	in1 := make([]float32, channels*spatial)
	in2 := make([]float32, channels*spatial)
	for i := range in1 {
		in1[i] = float32(i) + 1
		in2[i] = float32(i) + 100
	}
	if err := src1.WriteInputFP16(0, in1); err != nil {
		t.Fatal(err)
	}
	if err := src2.WriteInputFP16(0, in2); err != nil {
		t.Fatal(err)
	}
	if err := src1.Eval(); err != nil {
		t.Fatal(err)
	}
	if err := src2.Eval(); err != nil {
		t.Fatal(err)
	}

	got := make([]float32, len(in1))
	for _, tc := range []struct {
		name string
		src  *Model
		want []float32
	}{
		{"src1", src1, in1},
		{"src2", src2, in2},
		{"back_to_src1", src1, in1},
	} {
		if err := ShareSurface(tc.src, 0, dst, 0); err != nil {
			t.Fatalf("ShareSurface(%s): %v", tc.name, err)
		}
		if dst.InputSurface(0) != tc.src.OutputSurface(0) {
			t.Fatalf("ShareSurface(%s): surface pointer mismatch", tc.name)
		}
		if err := dst.Eval(); err != nil {
			t.Fatalf("dst.Eval(%s): %v", tc.name, err)
		}
		if err := dst.ReadOutputFP16(0, got); err != nil {
			t.Fatalf("dst.ReadOutputFP16(%s): %v", tc.name, err)
		}
		if !equalFP16(got, tc.want) {
			t.Errorf("%s output mismatch\ngot  %v\nwant %v", tc.name, got, tc.want)
		}
	}
}

func TestShareSurfaceLayoutValidation(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	src := compileTestIdentityFP16(t, c, 8, 4)
	defer src.Close()
	dst := compileTestIdentityFP16(t, c, 4, 4)
	defer dst.Close()

	origSurf := dst.InputSurface(0)
	origReq := dst.RawRequest()

	if err := ShareSurface(src, 0, dst, 0); err == nil {
		t.Fatal("ShareSurface succeeded for incompatible layouts, want error")
	}
	if dst.InputSurface(0) != origSurf || dst.RawRequest() != origReq {
		t.Fatal("failed ShareSurface mutated destination model state")
	}
}

func TestShareSurfaceMapFailureRollback(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	const channels, spatial = 8, 4
	src := compileTestIdentityFP16(t, c, channels, spatial)
	defer src.Close()
	dst := compileTestIdentityFP16(t, c, channels, spatial)
	defer dst.Close()

	srcIn := make([]float32, channels*spatial)
	dstIn := make([]float32, channels*spatial)
	for i := range srcIn {
		srcIn[i] = float32(i) + 1
		dstIn[i] = float32(i) + 50
	}
	if err := src.WriteInputFP16(0, srcIn); err != nil {
		t.Fatal(err)
	}
	if err := dst.WriteInputFP16(0, dstIn); err != nil {
		t.Fatal(err)
	}
	if err := src.Eval(); err != nil {
		t.Fatal(err)
	}

	origSurf := dst.InputSurface(0)
	origReq := dst.RawRequest()
	injected := errors.New("injected map failure")

	prevHook := mapRequestHook
	mapRequestHook = func(_ *Model, _ appleneuralengine.ANERequest) error {
		return injected
	}
	err := ShareSurface(src, 0, dst, 0)
	mapRequestHook = prevHook

	if !errors.Is(err, injected) {
		t.Fatalf("ShareSurface err = %v, want wrapped %v", err, injected)
	}
	if dst.InputSurface(0) != origSurf {
		t.Fatal("map failure mutated dst input surface")
	}
	if dst.RawRequest() != origReq {
		t.Fatal("map failure mutated dst request")
	}

	// Destination must still evaluate cleanly using its original mapped surface.
	if err := dst.Eval(); err != nil {
		t.Fatalf("dst.Eval after rollback: %v", err)
	}
	got := make([]float32, len(dstIn))
	if err := dst.ReadOutputFP16(0, got); err != nil {
		t.Fatal(err)
	}
	if !equalFP16(got, dstIn) {
		t.Errorf("dst output after rollback mismatch\ngot  %v\nwant %v", got, dstIn)
	}

	// Subsequent real ShareSurface must still succeed cleanly.
	if err := ShareSurface(src, 0, dst, 0); err != nil {
		t.Fatalf("ShareSurface after rollback: %v", err)
	}
	if err := dst.Eval(); err != nil {
		t.Fatalf("dst.Eval after recovery share: %v", err)
	}
	if err := dst.ReadOutputFP16(0, got); err != nil {
		t.Fatal(err)
	}
	if !equalFP16(got, srcIn) {
		t.Errorf("dst output after recovery share mismatch\ngot  %v\nwant %v", got, srcIn)
	}
}
